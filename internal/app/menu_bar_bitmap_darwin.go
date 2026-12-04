//go:build darwin

package app

import (
	"math"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// Match the typed NSBitmapImageRep initializer used by MyGo's own icon
// implementation. Register the bridge once, not on each animation frame.
var mbInitBitmap func(objc.ID, objc.SEL, uintptr, int, int, int, int, bool, bool, objc.ID, int, int) objc.ID
var mbBitmapData func(objc.ID, objc.SEL) unsafe.Pointer
var mbBitmapStride func(objc.ID, objc.SEL) int
var mbBitmapBridgeAttempted bool

func mbBitmapBridge() bool {
	if !mbBitmapBridgeAttempted {
		mbBitmapBridgeAttempted = true
		addr, err := purego.Dlsym(purego.RTLD_DEFAULT, "objc_msgSend")
		if err != nil || addr == 0 {
			return false
		}
		purego.RegisterFunc(&mbInitBitmap, addr)
		purego.RegisterFunc(&mbBitmapData, addr)
		purego.RegisterFunc(&mbBitmapStride, addr)
	}
	return mbInitBitmap != nil
}

// mbNewBitmap returns an owned rep with native-owned RGBA storage. The slice
// aliases that storage only while the rep is retained. Both source and frame
// use the same format and explicit stride, so copying preserves color/alpha.
func mbNewBitmap(w, h int) (objc.ID, []byte, int) {
	if w <= 0 || w > 16400 || h <= 0 || h > 128 || !mbBitmapBridge() {
		return 0, nil, 0
	}
	allocated := mbSend(mbClass("NSBitmapImageRep"), "alloc")
	if allocated == 0 {
		return 0, nil, 0
	}
	rep := mbInitBitmap(allocated, mbSel("initWithBitmapDataPlanes:pixelsWide:pixelsHigh:bitsPerSample:samplesPerPixel:hasAlpha:isPlanar:colorSpaceName:bytesPerRow:bitsPerPixel:"), 0, w, h, 8, 4, true, false, mbString("NSCalibratedRGBColorSpace"), w*4, 32)
	if rep == 0 {
		return 0, nil, 0
	}
	ptr := mbBitmapData(rep, mbSel("bitmapData"))
	stride := mbBitmapStride(rep, mbSel("bytesPerRow"))
	if ptr == nil || stride != w*4 {
		mbSend(rep, "release")
		return 0, nil, 0
	}
	return rep, unsafe.Slice((*byte)(ptr), stride*h), stride
}

// Draw the whole line once for each color, at 2x, into an explicit bitmap
// graphics context. Only this cold path invokes AppKit text rendering.
func mbLinePixels(text string, font, color objc.ID, width float64) ([]byte, int) {
	if font == 0 || color == 0 || width <= 0 || width > 8194 {
		return nil, 0
	}
	w, h := int(math.Ceil(width*menuBarRasterScale)), menuBarRasterHeight*menuBarRasterScale
	rep, data, stride := mbNewBitmap(w, h)
	if rep == 0 {
		return nil, 0
	}
	defer mbSend(rep, "release")
	clear(data)
	gc := mbClass("NSGraphicsContext")
	ctx := mbSend(gc, "graphicsContextWithBitmapImageRep:", rep)
	if ctx == 0 {
		return nil, 0
	}
	attrs := mbSend(mbClass("NSMutableDictionary"), "dictionary")
	mbSend(attrs, "setObject:forKey:", font, mbString("NSFont"))
	mbSend(attrs, "setObject:forKey:", color, mbString("NSColor"))
	str := mbString(text)
	size := objc.Send[nsSize](str, mbSel("sizeWithAttributes:"), attrs)
	mbSend(gc, "saveGraphicsState")
	mbSend(gc, "setCurrentContext:", ctx)
	transform := mbSend(mbClass("NSAffineTransform"), "transform")
	mbSend(transform, "scaleBy:", float64(menuBarRasterScale))
	mbSend(transform, "concat")
	mbSend(str, "drawAtPoint:withAttributes:", nsPoint{0, (menuBarRasterHeight - size.H) / 2}, attrs)
	mbSend(gc, "restoreGraphicsState")
	// A failed or unsupported drawing context must never silently replace
	// visible lyrics with an empty native image.
	for _, v := range data {
		if v != 0 {
			// The native context/rep can now go away; only Go-owned bytes are cached.
			return append([]byte(nil), data...), stride
		}
	}
	return nil, 0
}

// Publish a new immutable native bitmap only when the quantized crop changes.
// Unlike lockFocus-based images, this does no per-frame graphics context,
// glyph rendering, image resampling, or two-pass compositing.
func mbFrameImage(viewport float64, base, green []byte, srcStride int, crop menuBarPixelCrop, plain bool) objc.ID {
	w, h := int(math.Round(viewport*menuBarRasterScale)), menuBarRasterHeight*menuBarRasterScale
	rep, data, stride := mbNewBitmap(w, h)
	if rep == 0 {
		return 0
	}
	defer mbSend(rep, "release")
	if !menuBarCopyPixels(data, stride, base, green, srcStride, h, crop) {
		return 0
	}
	size := nsSize{viewport, menuBarRasterHeight}
	mbSend(rep, "setSize:", size)
	img := mbSend(mbSend(mbClass("NSImage"), "alloc"), "initWithSize:", size)
	if img == 0 {
		return 0
	}
	mbSend(img, "addRepresentation:", rep)
	if plain {
		mbSend(img, "setTemplate:", true)
	}
	return img
}
