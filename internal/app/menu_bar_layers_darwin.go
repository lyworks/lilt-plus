//go:build darwin

package app

import (
	"math"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// Experimental: attach to AppKit's existing backing layer, never replace it
// or force the status button into layer-hosting mode. The public NSStatusItem
// contract does not guarantee that custom layers are mirrored to the menu bar.
// Keep the image renderer and a user-controlled opt-out for that reason.
type menuBarLayerRenderer struct {
	parent, root, base, green objc.ID
	baseRep, greenRep         objc.ID
	crop                      menuBarPixelCrop
	bounds                    nsRect
	ready                     bool
	motion                    *menuBarNativeMotion
}

// Typed rect/boolean bridges avoid the reflective variadic Objective-C
// argument path on every frame. The arm64 CGRect ABI is the same as nsRect.
var mbLayerSetRect func(objc.ID, objc.SEL, nsRect)
var mbLayerSetBool func(objc.ID, objc.SEL, bool)

func mbLayerBridge() bool {
	if mbLayerSetRect != nil && mbLayerSetBool != nil {
		return true
	}
	addr, err := purego.Dlsym(purego.RTLD_DEFAULT, "objc_msgSend")
	if err != nil || addr == 0 {
		return false
	}
	purego.RegisterFunc(&mbLayerSetRect, addr)
	purego.RegisterFunc(&mbLayerSetBool, addr)
	return true
}

func mbLayerTransaction() func() {
	tx := mbClass("CATransaction")
	mbSend(tx, "begin")
	mbSend(tx, "setDisableActions:", true)
	return func() { mbSend(tx, "commit") }
}

// Each immutable strip is uploaded once. Keep the backing bitmap alive for
// the lifetime of its layer, including all subsequent crop updates.
func mbLayerStrip(data []byte, stride int) (rep, image objc.ID) {
	h := menuBarRasterHeight * menuBarRasterScale
	if stride <= 0 || stride%4 != 0 || len(data) != stride*h {
		return 0, 0
	}
	rep, dst, nativeStride := mbNewBitmap(stride/4, h)
	if rep == 0 {
		return 0, 0
	}
	if nativeStride != stride {
		mbSend(rep, "release")
		return 0, 0
	}
	copy(dst, data)
	image = mbSend(rep, "CGImage")
	if image == 0 {
		mbSend(rep, "release")
		return 0, 0
	}
	return rep, image
}

func (r *menuBarLayerRenderer) destroy() {
	if r.motion != nil {
		r.motion.destroy()
		r.motion = nil
	}
	if r.root != 0 {
		mbSend(r.root, "removeFromSuperlayer")
	}
	for _, layer := range []objc.ID{r.base, r.green} {
		if layer != 0 {
			mbSend(layer, "setContents:", objc.ID(0))
			mbSend(layer, "removeFromSuperlayer")
			mbSend(layer, "release")
		}
	}
	for _, obj := range []objc.ID{r.root, r.baseRep, r.greenRep} {
		if obj != 0 {
			mbSend(obj, "release")
		}
	}
}

func (d *menuBarLyrics) removeLayers() {
	if d.layers == nil {
		return
	}
	d.layers.destroy()
	d.layers = nil
	// The host has no native image/title while the layer is active. Force
	// the next backend to publish even when the lyric/crop has not changed.
	d.lyricImageShown = false
	d.shownTitle, d.shownSung = "", -1
	d.animationFrame = menuBarAnimationFrame{-1, -1}
	mbSend(d.host, "setImagePosition:", int(0))
}

func (d *menuBarLyrics) createLayers(parent objc.ID) *menuBarLayerRenderer {
	cls := mbClass("CALayer")
	if cls == 0 || mbClass("CATransaction") == 0 || parent == 0 || !mbLayerBridge() {
		return nil
	}
	r := &menuBarLayerRenderer{parent: parent}
	ok := false
	defer func() {
		if !ok {
			r.destroy()
		}
	}()
	newLayer := func() objc.ID { return mbSend(mbSend(cls, "alloc"), "init") }
	r.root, r.base = newLayer(), newLayer()
	if r.root == 0 || r.base == 0 {
		return nil
	}
	var img objc.ID
	r.baseRep, img = mbLayerStrip(d.animationBase, d.animationStride)
	if img == 0 {
		return nil
	}
	defer mbLayerTransaction()()
	mbSend(r.root, "setMasksToBounds:", true)
	mbSend(r.base, "setContentsScale:", float64(menuBarRasterScale))
	mbSend(r.base, "setContents:", img)
	mbSend(r.root, "addSublayer:", r.base)
	if !d.animationPlain {
		r.green = newLayer()
		if r.green == 0 {
			return nil
		}
		r.greenRep, img = mbLayerStrip(d.animationGreen, d.animationStride)
		if img == 0 {
			return nil
		}
		mbSend(r.green, "setContentsScale:", float64(menuBarRasterScale))
		mbSend(r.green, "setContents:", img)
		mbSend(r.root, "addSublayer:", r.green)
	}
	ok = true
	return r
}

func mbSetLayerSlice(layer objc.ID, slice menuBarLayerSlice) {
	if layer == 0 {
		return
	}
	if slice.Width <= 0 {
		mbLayerSetBool(layer, mbSel("setHidden:"), true)
		return
	}
	mbLayerSetRect(layer, mbSel("setFrame:"), mbRect(slice.X, 0, slice.Width, menuBarRasterHeight))
	mbLayerSetRect(layer, mbSel("setContentsRect:"), mbRect(slice.SourceX, 0, slice.SourceWidth, 1))
	mbLayerSetBool(layer, mbSel("setHidden:"), false)
}

func (d *menuBarLyrics) showLayers(text string, crop menuBarPixelCrop, now time.Time, position time.Duration, system bool) bool {
	parent := mbSend(d.host, "layer")
	if parent == 0 {
		return false
	}
	bounds := objc.Send[nsRect](parent, mbSel("bounds"))
	if bounds.Size.W < d.imageWidth || bounds.Size.H <= 0 {
		return false
	}
	base, green, ok := menuBarLayerSlices(crop, d.animationStride/4, int(math.Round(d.imageWidth*menuBarRasterScale)))
	if !ok {
		return false
	}
	if d.layers != nil && (d.layers.parent != parent || mbSend(d.layers.root, "superlayer") != parent) {
		// AppKit replaced/detached the backing layer. Do not enter a loop
		// fighting the system's ownership of the status button.
		return false
	}
	if d.layers == nil {
		d.layers = d.createLayers(parent)
		if d.layers == nil {
			return false
		}
	}
	r := d.layers
	if system {
		return d.showNativeMotion(r, text, bounds, position, now)
	}
	if r.ready && r.crop == crop && r.bounds == bounds {
		return true
	}
	defer mbLayerTransaction()()
	if !r.ready || r.bounds != bounds {
		mbLayerSetRect(r.root, mbSel("setFrame:"), mbRect(bounds.Origin.X+(bounds.Size.W-d.imageWidth)/2, bounds.Origin.Y+(bounds.Size.H-menuBarRasterHeight)/2, d.imageWidth, menuBarRasterHeight))
	}
	if !r.ready || r.crop != crop {
		mbSetLayerSlice(r.base, base)
		mbSetLayerSlice(r.green, green)
	}
	if !r.ready {
		mbSend(d.host, "setImage:", objc.ID(0))
		mbSend(d.host, "setTitle:", mbString(""))
		mbSend(d.host, "setImagePosition:", int(0))
		mbSend(parent, "addSublayer:", r.root)
		if mbSend(r.root, "superlayer") != parent {
			return false
		}
		mbSend(d.host, "setToolTip:", mbString(text))
	}
	r.crop, r.bounds, r.ready = crop, bounds, true
	d.lyricImageShown, d.imageShown = true, false
	d.shownTitle, d.shownSung = text, -1
	d.animationCrop, d.lastFrameAt = crop, now
	return true
}
