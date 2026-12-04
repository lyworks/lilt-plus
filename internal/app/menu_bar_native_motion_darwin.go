//go:build darwin

package app

import (
	"time"

	"github.com/ebitengine/purego/objc"
	"lilt/internal/lyrics"
	"lilt/internal/qqmusic"
)

// The full textures stay unchanged. Adjacent clip layers select the prefix
// and suffix without drawing the same antialiased glyph twice. Their common
// parent scrolls. Core Animation interpolates the geometry independently.
type menuBarNativeMotion struct {
	strip, baseClip, greenClip     objc.ID
	ready, moving                  bool
	started                        time.Time
	anchor, duration, lastPosition time.Duration
	lastPoll                       time.Time
	line                           *lyrics.Line
	track                          *qqmusic.Track
	next                           time.Duration
}

func (m *menuBarNativeMotion) destroy() {
	for _, layer := range []objc.ID{m.strip, m.baseClip, m.greenClip} {
		if layer != 0 {
			mbSend(layer, "removeAllAnimations")
			mbSend(layer, "removeFromSuperlayer")
			mbSend(layer, "release")
		}
	}
}

func (r *menuBarLayerRenderer) startMotion(width, textureWidth float64) bool {
	if mbClass("CAKeyframeAnimation") == 0 || mbClass("NSValue") == 0 || mbClass("NSNumber") == 0 {
		return false
	}
	m := &menuBarNativeMotion{}
	r.motion = m
	newLayer := func() objc.ID { return mbSend(mbSend(mbClass("CALayer"), "alloc"), "init") }
	m.strip, m.baseClip = newLayer(), newLayer()
	if m.strip == 0 || m.baseClip == 0 {
		return false
	}
	if r.green != 0 {
		m.greenClip = newLayer()
		if m.greenClip == 0 {
			return false
		}
	}
	mbSend(m.strip, "setAnchorPoint:", nsPoint{})
	mbLayerSetRect(m.strip, mbSel("setBounds:"), mbRect(0, 0, width, menuBarRasterHeight))
	mbSend(r.root, "addSublayer:", m.strip)
	mbSend(m.baseClip, "setAnchorPoint:", nsPoint{1, 0})
	mbSend(m.baseClip, "setPosition:", nsPoint{width, 0})
	mbSend(m.baseClip, "setMasksToBounds:", true)
	mbSend(m.strip, "addSublayer:", m.baseClip)
	mbLayerSetRect(r.base, mbSel("setFrame:"), mbRect(0, 0, textureWidth, menuBarRasterHeight))
	mbSend(m.baseClip, "addSublayer:", r.base)
	if m.greenClip != 0 {
		mbSend(m.greenClip, "setAnchorPoint:", nsPoint{})
		mbSend(m.greenClip, "setPosition:", nsPoint{})
		mbSend(m.greenClip, "setMasksToBounds:", true)
		mbSend(m.strip, "addSublayer:", m.greenClip)
		mbLayerSetRect(r.green, mbSel("setFrame:"), mbRect(0, 0, textureWidth, menuBarRasterHeight))
		mbSend(m.greenClip, "addSublayer:", r.green)
	}
	return true
}

func mbMotionNumber(n float64) objc.ID { return mbSend(mbClass("NSNumber"), "numberWithDouble:", n) }

// Model values are set to the endpoint before adding the animation. When
// it finishes or is removed, the layer never snaps to its previous model.
func mbMotionAnimate(layer objc.ID, path string, keys []menuBarMotionKey, scalar func(menuBarMotionKey) float64, box func(float64) objc.ID) bool {
	name := mbString(path)
	mbSend(layer, "removeAnimationForKey:", name)
	if len(keys) < 2 {
		return true
	}
	keys = menuBarMotionReduce(keys, scalar)
	if len(keys) == 2 && scalar(keys[0]) == scalar(keys[1]) {
		return true
	}
	duration := keys[len(keys)-1].At
	if duration <= 0 {
		return true
	}
	values, times := mbSend(mbClass("NSMutableArray"), "array"), mbSend(mbClass("NSMutableArray"), "array")
	animation := mbSend(mbClass("CAKeyframeAnimation"), "animationWithKeyPath:", name)
	if values == 0 || times == 0 || animation == 0 {
		return false
	}
	for _, k := range keys {
		v, t := box(scalar(k)), mbMotionNumber(float64(k.At)/float64(duration))
		if v == 0 || t == 0 {
			return false
		}
		mbSend(values, "addObject:", v)
		mbSend(times, "addObject:", t)
	}
	mbSend(animation, "setValues:", values)
	mbSend(animation, "setKeyTimes:", times)
	mbSend(animation, "setCalculationMode:", mbString("linear"))
	if timing := mbSend(mbClass("CAMediaTimingFunction"), "functionWithName:", mbString("linear")); timing != 0 {
		mbSend(animation, "setTimingFunction:", timing)
	}
	mbSend(animation, "setDuration:", duration.Seconds())
	mbSend(layer, "addAnimation:forKey:", animation, name)
	return mbSend(layer, "animationForKey:", name) != 0
}

func (d *menuBarLyrics) showNativeMotion(r *menuBarLayerRenderer, text string, bounds nsRect, position time.Duration, now time.Time) bool {
	width := d.animationAdvances[len(d.animationAdvances)-1]
	// Don't animate ahead while playback is loading, paused, or stalled.
	moving := d.lastPlaying && !d.a.pl.Loading()
	if r.motion != nil && r.motion.ready && position == r.motion.lastPosition && now.Sub(r.motion.lastPoll) >= 50*time.Millisecond {
		moving = false
	}
	if r.motion != nil && r.motion.ready && r.bounds == bounds && r.motion.line == d.timeline.line && r.motion.track == d.lastTrack && r.motion.next == d.timeline.next {
		m := r.motion
		m.lastPosition, m.lastPoll = position, now
		if !menuBarMotionNeedsPlan(m.ready, m.moving, moving, m.anchor, position, now.Sub(m.started), m.duration) {
			return true
		}
	}
	keys := menuBarMotionPlan(&d.timeline, d.animationAdvances, d.imageWidth, position, moving, d.animationPlain)
	if len(keys) == 0 {
		return false
	}
	defer mbLayerTransaction()()
	if r.motion == nil && !r.startMotion(width, float64(d.animationStride/4)/menuBarRasterScale) {
		return false
	}
	m := r.motion
	end := keys[len(keys)-1]
	mbLayerSetRect(r.root, mbSel("setFrame:"), mbRect(bounds.Origin.X+(bounds.Size.W-d.imageWidth)/2, bounds.Origin.Y+(bounds.Size.H-menuBarRasterHeight)/2, d.imageWidth, menuBarRasterHeight))
	mbSend(m.strip, "setPosition:", nsPoint{end.X, 0})
	mbLayerSetRect(m.baseClip, mbSel("setBounds:"), mbRect(end.Sweep, 0, width-end.Sweep, menuBarRasterHeight))
	if m.greenClip != 0 {
		mbLayerSetRect(m.greenClip, mbSel("setBounds:"), mbRect(0, 0, end.Sweep, menuBarRasterHeight))
	}
	x := func(k menuBarMotionKey) float64 { return k.X }
	sweep := func(k menuBarMotionKey) float64 { return k.Sweep }
	if !mbMotionAnimate(m.strip, "position.x", keys, x, mbMotionNumber) {
		return false
	}
	if m.greenClip != 0 {
		rect := func(x, w float64) objc.ID {
			return mbSend(mbClass("NSValue"), "valueWithRect:", mbRect(x, 0, w, menuBarRasterHeight))
		}
		if !mbMotionAnimate(m.baseClip, "bounds", keys, sweep, func(s float64) objc.ID { return rect(s, width-s) }) ||
			!mbMotionAnimate(m.greenClip, "bounds", keys, sweep, func(s float64) objc.ID { return rect(0, s) }) {
			return false
		}
	}
	if !r.ready {
		mbSend(d.host, "setImage:", objc.ID(0))
		mbSend(d.host, "setTitle:", mbString(""))
		mbSend(d.host, "setImagePosition:", int(0))
		mbSend(r.parent, "addSublayer:", r.root)
		if mbSend(r.root, "superlayer") != r.parent {
			return false
		}
		mbSend(d.host, "setToolTip:", mbString(text))
	}
	m.ready, m.moving, m.started, m.anchor, m.duration = true, moving, now, position, end.At
	m.line, m.track, m.next = d.timeline.line, d.lastTrack, d.timeline.next
	m.lastPosition, m.lastPoll = position, now
	r.bounds, r.ready = bounds, true
	d.lyricImageShown, d.imageShown = true, false
	d.shownTitle, d.shownSung = text, -1
	d.lastFrameAt = now
	return true
}
