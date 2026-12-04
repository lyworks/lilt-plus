//go:build darwin

package app

import (
	"fmt"
	"log"
	"math"
	"os"
	"time"
	"unicode/utf16"

	"github.com/ebitengine/purego/objc"
	"github.com/egoist/mygo"

	"lilt/internal/qqmusic"
)

// AppKit owns the status button's rendered title/image. Unlike custom child
// views, these are the public representation that macOS can mirror into its
// menu bar. All AppKit work below is on the main thread.
const (
	menuBarTick     = time.Second / 30
	menuBarIdleTick = 120 * time.Millisecond
)

type menuBarLyrics struct {
	a                                                   *app
	bar, item, host, target, tracking, font, attributes objc.ID
	controlsImage                                       objc.ID
	controlsKey                                         string
	trackingHover, hover, imageShown                    bool
	refreshing, menuOpen, wasLocal                      bool
	shownTitle, text                                    string
	frames                                              []string
	track                                               *qqmusic.Track
	started                                             time.Time
	timer                                               *time.Timer
	width, imageWidth, fontSize, screenWidth            float64
	screenChecked                                       time.Time
	shownSung                                           int
	lyricImageShown                                     bool
	animationText                                       string
	animationWidth                                      float64
	animationPlain                                      bool
	animationFont                                       objc.ID
	animationAppearance                                 objc.ID
	animationBase, animationGreen                       []byte
	animationStride                                     int
	animationCrop                                       menuBarPixelCrop
	appearanceChecked, pointerChecked                   time.Time
	lastTrack                                           *qqmusic.Track
	lastPlaying, lastLoaded                             bool
	timeline                                            menuBarTimeline
	lastSettings                                        menuBarRefreshSettings
	animationAdvances                                   []float64
	animationFailed                                     bool
	animationFrame                                      menuBarAnimationFrame
	lastFrameAt                                         time.Time
	layers                                              *menuBarLayerRenderer
	layerRetry, systemRetry                             menuBarBackendRetry
	activeBackend                                       string
	controlPress                                        *menuBarControlPress
	controlReleaseTimer                                 *time.Timer
	controlRelease                                      menuBarControlRelease
}

type menuBarRefreshSettings struct {
	width, font                   int
	plain, legacy, layers, system bool
}

func (d *menuBarLyrics) settingsKey() menuBarRefreshSettings {
	s := &d.a.settings
	return menuBarRefreshSettings{s.MenuBarLyricsWidth, s.MenuBarLyricsFontSize, s.MenuBarLyricsPlain, s.MenuBarLyricsLegacy, s.MenuBarLyricsLayers, s.MenuBarLyricsLayers && s.MenuBarLyricsSystemMotion}
}

var menuBarTargetClass objc.Class
var menuBarTargets = map[objc.ID]*menuBarLyrics{}

// These helpers are confined to the AppKit main thread. In particular,
// objc.RegisterName takes the runtime's global lock: cache selectors/classes.
var mbSelectors = map[string]objc.SEL{}
var mbClasses = map[string]objc.ID{}

func mbSel(name string) objc.SEL {
	if sel := mbSelectors[name]; sel != 0 {
		return sel
	}
	sel := objc.RegisterName(name)
	mbSelectors[name] = sel
	return sel
}
func mbClass(name string) objc.ID {
	if cls := mbClasses[name]; cls != 0 {
		return cls
	}
	cls := objc.ID(objc.GetClass(name))
	if cls != 0 {
		mbClasses[name] = cls
	}
	return cls
}
func mbSend(obj objc.ID, name string, args ...any) objc.ID { return obj.Send(mbSel(name), args...) }
func mbString(text string) objc.ID                         { return mbSend(mbClass("NSString"), "stringWithUTF8String:", text) }
func mbRect(x, y, w, h float64) nsRect                     { return nsRect{nsPoint{x, y}, nsSize{w, h}} }
func mbPool() func() {
	pool := mbSend(mbSend(mbClass("NSAutoreleasePool"), "alloc"), "init")
	return func() { mbSend(pool, "drain") }
}

func registerMenuBarTarget() error {
	if menuBarTargetClass != 0 {
		return nil
	}
	methods := []objc.MethodDef{
		{Cmd: mbSel("mouseEntered:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) {
			if d := menuBarTargets[self]; d != nil {
				d.trackingHover = true
				d.pointerChecked = time.Time{}
				d.refresh()
			}
		}},
		{Cmd: mbSel("mouseExited:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) {
			if d := menuBarTargets[self]; d != nil {
				d.trackingHover = false
				d.pointerChecked = time.Time{}
				d.refresh()
			}
		}},
		{Cmd: mbSel("liltPlusHostClick:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) {
			if d := menuBarTargets[self]; d != nil {
				d.click()
			}
		}},
		{Cmd: mbSel("liltPlusMenuControl:"), Fn: func(self objc.ID, _ objc.SEL, sender objc.ID) {
			if d := menuBarTargets[self]; d != nil {
				d.control(objc.Send[int](sender, mbSel("tag")))
			}
		}},
	}
	class, err := objc.RegisterClass("LiltPlusMenuBarTargetV2", objc.GetClass("NSObject"), nil, nil, methods)
	if err == nil {
		menuBarTargetClass = class
	}
	return err
}

func (a *app) syncMenuBarLyrics() {
	if a.quitting || !a.settings.MenuBarLyrics {
		a.destroyMenuBarLyrics()
		return
	}
	if a.menuBarLyrics != nil || a.win == nil || a.pl == nil {
		return
	}
	d := &menuBarLyrics{a: a}
	if err := d.create(); err != nil {
		d.destroy()
		log.Printf("menu bar lyrics: %v", err)
		a.settings.MenuBarLyrics = false
		a.settings.save()
		a.toast = "无法创建菜单栏歌词"
		return
	}
	a.menuBarLyrics = d
	d.refresh()
}
func (a *app) refreshMenuBarLyrics() {
	if d := a.menuBarLyrics; d != nil && !a.quitting {
		// One clock drives animation, even when the main window is closed.
		// Do not run the renderer again on unrelated main-window redraws.
		// Playback/settings transitions still update immediately.
		if a.pl != nil {
			_, loaded := a.pl.Lyrics()
			if d.settingsKey() != d.lastSettings || a.pl.Current() != d.lastTrack || a.pl.Playing() != d.lastPlaying || loaded != d.lastLoaded {
				d.refresh()
			}
		}
	}
}
func (a *app) destroyMenuBarLyrics() {
	if d := a.menuBarLyrics; d != nil {
		a.menuBarLyrics = nil
		d.destroy()
	}
}
func (d *menuBarLyrics) live() bool { return d.a.menuBarLyrics == d && !d.a.quitting && d.a.pl != nil }

func (d *menuBarLyrics) create() error {
	defer mbPool()()
	if err := registerMenuBarTarget(); err != nil {
		return err
	}
	d.target = mbSend(mbSend(objc.ID(menuBarTargetClass), "alloc"), "init")
	if d.target == 0 {
		return fmt.Errorf("menu bar target unavailable")
	}
	menuBarTargets[d.target] = d
	d.bar = mbSend(mbClass("NSStatusBar"), "systemStatusBar")
	d.item = mbSend(d.bar, "statusItemWithLength:", menuBarWidth(d.a.settings.MenuBarLyricsWidth, 0))
	if d.item == 0 {
		return fmt.Errorf("NSStatusItem unavailable")
	}
	mbSend(d.item, "retain")
	// Reset the position saved by the broken custom-view item once.
	mbSend(d.item, "setAutosaveName:", mbString("lilt-plus-lyrics-native"))
	d.host = mbSend(d.item, "button")
	if d.host == 0 {
		return fmt.Errorf("NSStatusBarButton unavailable")
	}
	mbSend(d.item, "setVisible:", true)
	mbSend(d.host, "setTitle:", mbString("Lilt Plus"))
	d.shownTitle = "Lilt Plus"
	mbSend(d.host, "setTarget:", d.target)
	mbSend(d.host, "setAction:", mbSel("liltPlusHostClick:"))
	// Track both edges when AppKit delivers them. Mirrored status items can
	// invoke the action on mouse-down even with an up-only mask.
	mbSend(d.host, "sendActionOn:", uint(1<<1|1<<2))
	d.updateLayout(time.Now())
	// Owner is our target, not a child view. Pointer polling supplements
	// tracking where the OS does not deliver enter/exit events.
	d.tracking = mbSend(mbSend(mbClass("NSTrackingArea"), "alloc"), "initWithRect:options:owner:userInfo:", nsRect{}, uint(0x01|0x80|0x200), d.target, objc.ID(0))
	if d.tracking != 0 {
		mbSend(d.host, "addTrackingArea:", d.tracking)
	}
	return nil
}

func (d *menuBarLyrics) destroy() {
	defer mbPool()()
	if d.timer != nil {
		d.timer.Stop()
		d.timer = nil
	}
	delete(menuBarTargets, d.target)
	if d.controlReleaseTimer != nil {
		d.controlReleaseTimer.Stop()
		d.controlReleaseTimer = nil
	}
	d.controlPress = nil
	d.releaseAnimation()
	if d.host != 0 {
		mbSend(d.host, "setTarget:", objc.ID(0))
		if d.tracking != 0 {
			mbSend(d.host, "removeTrackingArea:", d.tracking)
		}
		mbSend(d.host, "setImage:", objc.ID(0))
	}
	if d.tracking != 0 {
		mbSend(d.tracking, "release")
	}
	if d.item != 0 {
		mbSend(d.bar, "removeStatusItem:", d.item)
		mbSend(d.item, "release")
	}
	if d.controlsImage != 0 {
		mbSend(d.controlsImage, "release")
	}
	if d.attributes != 0 {
		mbSend(d.attributes, "release")
	}
	if d.target != 0 {
		mbSend(d.target, "release")
	}
}

func mbContains(r nsRect, p nsPoint) bool {
	return r.Size.W > 0 && r.Size.H > 0 && p.X >= r.Origin.X && p.X < r.Origin.X+r.Size.W && p.Y >= r.Origin.Y && p.Y < r.Origin.Y+r.Size.H
}

// Do not infer a mirrored status item's click position from its event:
// macOS can report the middle of the backing window for every click.
func (d *menuBarLyrics) pointer() (nsPoint, bool, bool) {
	p := objc.Send[nsPoint](mbClass("NSEvent"), mbSel("mouseLocation"))
	inBar := false
	screens := mbSend(mbClass("NSScreen"), "screens")
	for i := uint(0); i < objc.Send[uint](screens, mbSel("count")); i++ {
		s := mbSend(screens, "objectAtIndex:", i)
		f := objc.Send[nsRect](s, mbSel("frame"))
		v := objc.Send[nsRect](s, mbSel("visibleFrame"))
		top := f.Origin.Y + f.Size.H
		h := top - (v.Origin.Y + v.Size.H)
		if h < 24 {
			h = 24
		}
		if mbContains(mbRect(f.Origin.X, top-h, f.Size.W, h), p) {
			inBar = true
			break
		}
	}
	win := mbSend(d.host, "window")
	if win == 0 || !inBar || !objc.Send[bool](d.item, mbSel("isVisible")) {
		return nsPoint{}, false, inBar
	}
	f := objc.Send[nsRect](win, mbSel("frame"))
	if !mbContains(f, p) {
		return nsPoint{}, false, inBar
	}
	return nsPoint{p.X - f.Origin.X, p.Y - f.Origin.Y}, true, inBar
}

var menuBarControlDebug = os.Getenv("LILT_PLUS_MENU_BAR_DEBUG") == "1"

func (d *menuBarLyrics) control(index int) {
	if !d.live() || d.a.pl.Current() == nil {
		return
	}
	if menuBarControlDebug {
		log.Printf("menu bar control: dispatch index=%d playing=%t liked=%t", index, d.a.pl.Playing(), d.a.isLiked(d.a.pl.Current()))
	}
	switch index {
	case 0:
		d.a.pl.Prev()
	case 1:
		d.a.pl.TogglePlay()
	case 2:
		d.a.pl.Next()
	case 3:
		d.a.likeCurrent()
	default:
		return
	}
	d.a.redraw()
}

// The status item is a single native button containing four drawn controls.
// Keep their press/release state separate from AppKit's host button action.
func mbLeftPressed() bool {
	return objc.Send[uint](mbClass("NSEvent"), mbSel("pressedMouseButtons"))&1 != 0
}

func (d *menuBarLyrics) visibleControlIndex() (int, bool) {
	point, local, _ := d.pointer()
	if !local || !d.imageShown {
		return -1, false
	}
	return menuBarControlIndex(point.X, d.width, d.imageWidth), true
}

// If a mirrored item sends only the press action, check for release while
// that press is outstanding. There is no additional idle/animation timer.
func (d *menuBarLyrics) waitControlRelease(press *menuBarControlPress) {
	// A tap may already be up when its down action arrives. Give the native
	// up callback a short opportunity to arrive before polling the fallback.
	d.controlReleaseTimer = time.AfterFunc(30*time.Millisecond, func() {
		mygo.RunOnMain(func() {
			if !d.live() || d.controlPress != press {
				return
			}
			d.controlReleaseTimer = nil
			if mbLeftPressed() {
				d.waitControlRelease(press)
				return
			}
			d.finishControlPress(0, false)
		})
	})
}

func (d *menuBarLyrics) finishControlPress(stamp float64, mouseUp bool) {
	press := d.controlPress
	if press == nil {
		return
	}
	d.controlPress = nil
	if d.controlReleaseTimer != nil {
		d.controlReleaseTimer.Stop()
		d.controlReleaseTimer = nil
	}
	// Mark the release before invoking playback: a queued native action for
	// the same mouse event must not trigger a second command.
	defer mbPool()()
	if !d.controlRelease.claim(stamp, mouseUp, mbControlUptime()) {
		return
	}
	index, visible := d.visibleControlIndex()
	i := press.release(index, visible)
	if menuBarControlDebug {
		log.Printf("menu bar control: finish start=%d end=%d visible=%t nativeUp=%t dispatch=%d", press.index, index, visible, mouseUp, i)
	}
	if i >= 0 {
		d.control(i)
	}
}

func mbControlUptime() float64 {
	info := mbSend(mbClass("NSProcessInfo"), "processInfo")
	return objc.Send[float64](info, mbSel("systemUptime"))
}

func mbControlEvent() (stamp float64, edge menuBarControlEdge) {
	event := mbSend(mbSend(mbClass("NSApplication"), "sharedApplication"), "currentEvent")
	if event == 0 {
		return 0, menuBarEdgeUnknown
	}
	kind := objc.Send[uint](event, mbSel("type"))
	switch kind {
	case 1: // NSEventTypeLeftMouseDown
		edge = menuBarEdgeDown
	case 2: // NSEventTypeLeftMouseUp
		edge = menuBarEdgeUp
	default:
		return 0, menuBarEdgeUnknown
	}
	return objc.Send[float64](event, mbSel("timestamp")), edge
}

func (d *menuBarLyrics) click() {
	if !d.live() || d.menuOpen {
		return
	}
	defer mbPool()()
	pressed := mbLeftPressed()
	stamp, edge := mbControlEvent()
	if d.controlRelease.seen(stamp) {
		return
	}
	index, visible := d.visibleControlIndex()
	action := menuBarRouteControl(edge, pressed, d.controlPress != nil)
	if menuBarControlDebug {
		log.Printf("menu bar control: edge=%d stamp=%.6f pressed=%t pending=%t index=%d visible=%t action=%d", edge, stamp, pressed, d.controlPress != nil, index, visible, action)
	}
	if d.controlPress != nil {
		if action == menuBarActionFinish {
			d.finishControlPress(stamp, edge == menuBarEdgeUp)
		}
		return
	}
	if visible {
		switch action {
		case menuBarActionBegin:
			d.controlPress = &menuBarControlPress{index: index}
			d.waitControlRelease(d.controlPress)
		case menuBarActionReleaseOnly:
			// Consume an up-only callback before invoking any command/redraw.
			if d.controlRelease.claim(stamp, edge == menuBarEdgeUp, mbControlUptime()) && index >= 0 {
				d.control(index)
			}
		}
		return
	}
	// Fallback for mirrored/overflow items or systems that do not send hover.
	// Use a real NSMenu so all four actions remain accessible.
	d.popupControls()
}

func (d *menuBarLyrics) popupControls() {
	d.menuOpen = true
	defer func() { d.menuOpen = false; d.refresh() }()
	menu := mbSend(mbSend(mbClass("NSMenu"), "alloc"), "initWithTitle:", mbString("Lilt Plus"))
	if menu == 0 {
		return
	}
	defer mbSend(menu, "release")
	mbSend(menu, "setAutoenablesItems:", false)
	track := d.a.pl.Current()
	_, titles := d.controlState(track, d.a.pl.Playing())
	for i, title := range titles {
		item := mbSend(mbSend(mbClass("NSMenuItem"), "alloc"), "initWithTitle:action:keyEquivalent:", mbString(title), mbSel("liltPlusMenuControl:"), mbString(""))
		if item == 0 {
			continue
		}
		mbSend(item, "setTarget:", d.target)
		mbSend(item, "setTag:", i)
		mbSend(item, "setEnabled:", track != nil)
		mbSend(menu, "addItem:", item)
		mbSend(item, "release")
	}
	// The native status item places the menu; same pattern as MyGo's tray.
	item := mbSend(d.item, "retain")
	defer mbSend(item, "release")
	mbSend(item, "setMenu:", menu)
	mbSend(d.host, "performClick:", objc.ID(0))
	if mbSend(item, "menu") == menu {
		mbSend(item, "setMenu:", objc.ID(0))
	}
}

func (d *menuBarLyrics) controlState(track *qqmusic.Track, playing bool) ([4]string, [4]string) {
	images := [4]string{"backward.end.fill", "play.fill", "forward.end.fill", "heart"}
	titles := [4]string{"上一首", "播放", "下一首", "喜欢"}
	if playing {
		images[1], titles[1] = "pause.fill", "暂停"
	}
	if track != nil && d.a.isLiked(track) {
		images[3], titles[3] = "heart.fill", "取消喜欢"
	}
	return images, titles
}

// Compose a single native template image rather than adding subviews. AppKit
// draws it using the menu bar's actual light/dark appearance.
func (d *menuBarLyrics) makeControls(images [4]string, titles [4]string) objc.ID {
	var symbols [4]objc.ID
	for i, name := range images {
		symbols[i] = mbSend(mbClass("NSImage"), "imageWithSystemSymbolName:accessibilityDescription:", mbString(name), mbString(titles[i]))
		if symbols[i] == 0 {
			return 0
		}
	}
	img := mbSend(mbSend(mbClass("NSImage"), "alloc"), "initWithSize:", nsSize{d.imageWidth, 18})
	if img == 0 {
		return 0
	}
	mbSend(img, "lockFocus")
	for i, symbol := range symbols {
		size := objc.Send[nsSize](symbol, mbSel("size"))
		if size.W <= 0 || size.H <= 0 {
			continue
		}
		w, h := 16.0, 16.0
		if size.W > size.H {
			h *= size.H / size.W
		} else {
			w *= size.W / size.H
		}
		center := (float64(i) + 0.5) * d.imageWidth / 4
		mbSend(symbol, "drawInRect:fromRect:operation:fraction:", mbRect(center-w/2, (18-h)/2, w, h), nsRect{}, uint(2), float64(1))
	}
	mbSend(img, "unlockFocus")
	mbSend(img, "setTemplate:", true)
	return img
}

func (d *menuBarLyrics) showControls(track *qqmusic.Track, playing bool) bool {
	images, titles := d.controlState(track, playing)
	key := images[1] + images[3]
	if d.controlsKey != key || d.controlsImage == 0 {
		img := d.makeControls(images, titles)
		if img == 0 {
			return false
		} // keep visible lyrics; click opens native menu
		if d.controlsImage != 0 {
			mbSend(d.controlsImage, "release")
		}
		d.controlsImage, d.controlsKey = img, key
		d.imageShown = false
	}
	if !d.imageShown {
		d.removeLayers()
		mbSend(d.host, "setTitle:", mbString(""))
		mbSend(d.host, "setImage:", d.controlsImage)
		mbSend(d.host, "setImagePosition:", int(1)) // NSImageOnly
		mbSend(d.host, "setToolTip:", mbString("上一首 · 播放/暂停 · 下一首 · 喜欢"))
		d.imageShown = true
		d.lyricImageShown = false
		d.shownTitle = ""
		d.shownSung = -1
	}
	return true
}

// Use the logical width of the display hosting this status item. A status
// item may be hidden when the OS runs out of room; never fight its placement.
func (d *menuBarLyrics) updateLayout(now time.Time) {
	if d.screenChecked.IsZero() || now.Sub(d.screenChecked) >= time.Second {
		d.screenChecked = now
		var screen objc.ID
		if win := mbSend(d.host, "window"); win != 0 {
			screen = mbSend(win, "screen")
		}
		if screen == 0 {
			screen = mbSend(mbClass("NSScreen"), "mainScreen")
		}
		if screen != 0 {
			d.screenWidth = objc.Send[nsRect](screen, mbSel("frame")).Size.W
		}
	}
	width := menuBarWidth(d.a.settings.MenuBarLyricsWidth, d.screenWidth)
	fontSize := menuBarFontSize(d.a.settings.MenuBarLyricsFontSize)
	if width != d.width {
		d.width, d.imageWidth = width, width-16
		mbSend(d.item, "setLength:", width)
		d.controlsKey = "" // recreate the controls at the new width
		d.frames = nil
	}
	if d.attributes == 0 || fontSize != d.fontSize {
		font := mbSend(mbClass("NSFont"), "menuBarFontOfSize:", fontSize)
		if font != 0 {
			attrs := mbSend(mbClass("NSDictionary"), "dictionaryWithObject:forKey:", font, mbString("NSFont"))
			if attrs != 0 {
				mbSend(attrs, "retain")
				if d.attributes != 0 {
					mbSend(d.attributes, "release")
				}
				d.font, d.attributes, d.fontSize = font, attrs, fontSize
				mbSend(d.host, "setFont:", font)
				d.frames = nil
				d.shownSung = -1 // redraw even if the text itself is unchanged
			}
		}
	}
}

// The plain title remains the known-working fallback. Keep the native
// uncolored suffix attributes and only paint the completed prefix green.
func (d *menuBarLyrics) setLyricTitle(title string, sung int) {
	mbSend(d.host, "setTitle:", mbString(title))
	if sung <= 0 {
		return
	}
	if !objc.Send[bool](d.host, mbSel("respondsToSelector:"), mbSel("setAttributedTitle:")) {
		return
	}
	base := mbSend(d.host, "attributedTitle")
	if base == 0 {
		return
	}
	styled := mbSend(base, "mutableCopy")
	if styled == 0 {
		return
	}
	defer mbSend(styled, "release")
	chars := []rune(title)
	length := uint(len(utf16.Encode(chars[:min(sung, len(chars))])))
	if length == 0 || length > objc.Send[uint](styled, mbSel("length")) {
		return
	}
	green := mbSend(mbClass("NSColor"), "systemGreenColor")
	if green == 0 {
		return
	}
	// NSRange is two NSUInteger fields on both supported 64-bit Mac ABIs.
	mbSend(styled, "addAttribute:value:range:", mbString("NSColor"), green, struct{ Location, Length uint }{0, length})
	mbSend(d.host, "setAttributedTitle:", styled)
}

func (d *menuBarLyrics) measure(text string) float64 {
	if d.attributes == 0 {
		return float64(len([]rune(text))) * 14
	}
	return objc.Send[nsSize](mbString(text), mbSel("sizeWithAttributes:"), d.attributes).W
}
func (d *menuBarLyrics) showTitle(text string, sung int, track *qqmusic.Track, playing bool, now time.Time) {
	d.removeLayers()
	if d.imageShown || d.lyricImageShown {
		mbSend(d.host, "setImage:", objc.ID(0))
		mbSend(d.host, "setImagePosition:", int(0)) // NSNoImage
		d.imageShown = false
		d.lyricImageShown = false
		d.shownTitle, d.shownSung = "", -1
		d.started = now
		mbSend(d.host, "setToolTip:", mbString(text))
	}
	if text != d.text || track != d.track || len(d.frames) == 0 {
		d.text, d.track, d.started = text, track, now
		d.frames = menuBarTitleFrames(text, d.width-18, d.measure)
		mbSend(d.host, "setToolTip:", mbString(text))
	}
	index := menuBarTitleFrameIndex(len(d.frames), now.Sub(d.started), playing)
	title := d.frames[index]
	visibleSung := menuBarVisibleSung(title, index, sung)
	if d.a.settings.MenuBarLyricsPlain {
		visibleSung = 0
	}
	if title != d.shownTitle || visibleSung != d.shownSung {
		d.setLyricTitle(title, visibleSung)
		d.shownTitle, d.shownSung = title, visibleSung
	}
}

// Render the line twice, once in the native foreground color and once in
// green. Cache both strips; per-frame work only crops/composites the strips
// into a small native status-button image, never installs custom subviews.
func (d *menuBarLyrics) releaseAnimation() {
	d.removeLayers()
	for _, obj := range []objc.ID{d.animationAppearance, d.animationFont} {
		if obj != 0 {
			mbSend(obj, "release")
		}
	}
	d.animationBase, d.animationGreen = nil, nil
	d.animationAppearance, d.animationFont = 0, 0
	d.animationStride = 0
	d.animationCrop = menuBarPixelCrop{}
	d.appearanceChecked = time.Time{}
	d.animationAdvances = nil
	d.animationText = ""
	d.animationFailed = false
}

func (d *menuBarLyrics) prepareAnimation(text string, plain bool, now time.Time) bool {
	sameLine := text == d.animationText && d.imageWidth == d.animationWidth && plain == d.animationPlain && d.font == d.animationFont
	if sameLine && now.Sub(d.appearanceChecked) < 250*time.Millisecond {
		return !d.animationFailed && d.animationBase != nil
	}
	appearance := mbSend(d.host, "effectiveAppearance")
	d.appearanceChecked = now
	sameAppearance := appearance == d.animationAppearance || (appearance != 0 && d.animationAppearance != 0 && objc.Send[bool](appearance, mbSel("isEqual:"), d.animationAppearance))
	if sameLine && sameAppearance {
		return !d.animationFailed && d.animationBase != nil
	}
	d.releaseAnimation()
	d.appearanceChecked = now
	d.animationText, d.animationWidth, d.animationPlain = text, d.imageWidth, plain
	runes := []rune(text)
	if len(runes) > 256 {
		runes = runes[:256]
		text = string(runes)
	}
	d.animationFont, d.animationAppearance = d.font, appearance
	for _, obj := range []objc.ID{appearance, d.font} {
		if obj != 0 {
			mbSend(obj, "retain")
		}
	}
	d.animationFailed = true
	if d.font == 0 || len(runes) == 0 {
		return false
	}
	// Keep all advances monotonic (combining marks can have zero advance).
	d.animationAdvances = make([]float64, len(runes)+1)
	for i := 1; i <= len(runes); i++ {
		d.animationAdvances[i] = max(d.animationAdvances[i-1], d.measure(string(runes[:i])))
	}
	width := d.animationAdvances[len(runes)]
	if width <= 0 || width > 8192 {
		return false
	}
	// Resolve dynamic colors against the status button's own appearance,
	// rather than the music window's theme. Match MyGo's AppKit drawing path.
	appearanceClass := mbClass("NSAppearance")
	previous := mbSend(appearanceClass, "currentAppearance")
	if appearance != 0 {
		mbSend(appearanceClass, "setCurrentAppearance:", appearance)
		defer mbSend(appearanceClass, "setCurrentAppearance:", previous)
	}
	baseColor := mbSend(mbClass("NSColor"), "controlTextColor")
	if plain && !d.lastSettings.layers {
		baseColor = mbSend(mbClass("NSColor"), "blackColor")
	}
	// Add sub-point slack at the end for the glyphs' ink bounds.
	d.animationBase, d.animationStride = mbLinePixels(text, d.font, baseColor, math.Ceil(width)+2)
	if !plain {
		var greenStride int
		d.animationGreen, greenStride = mbLinePixels(text, d.font, mbSend(mbClass("NSColor"), "systemGreenColor"), math.Ceil(width)+2)
		if greenStride != d.animationStride {
			d.animationGreen = nil
		}
	}
	d.animationFailed = d.animationBase == nil || (!plain && d.animationGreen == nil)
	// Force a first draw after a line, appearance, font or width change.
	d.animationFrame = menuBarAnimationFrame{-1, -1}
	return !d.animationFailed
}

// Report the actual backend, independently of the saved preferences.
func (d *menuBarLyrics) reportBackend(backend string) {
	if d.activeBackend != backend {
		d.activeBackend = backend
		log.Printf("menu bar lyrics: active backend: %s", backend)
	}
}

func (d *menuBarLyrics) showAnimation(text string, sung float64, elapsed time.Duration, now time.Time, position time.Duration) bool {
	plain := d.a.settings.MenuBarLyricsPlain
	if !d.prepareAnimation(text, plain, now) {
		return false
	}
	frame := menuBarAnimationGeometry(d.animationAdvances, d.imageWidth, sung, elapsed, plain)
	width := d.animationAdvances[len(d.animationAdvances)-1]
	crop := menuBarCrop(d.imageWidth, width, frame)
	if d.lastSettings.layers && d.layerRetry.ready(now) {
		if d.lastSettings.system && d.systemRetry.ready(now) {
			// A manual layer tree must be rebuilt before starting system motion.
			if d.layers != nil && d.layers.motion == nil {
				d.removeLayers()
			}
			if d.showLayers(text, crop, now, position, true) {
				d.layerRetry.reset()
				d.systemRetry.reset()
				d.reportBackend("system animation")
				return true
			}
			d.removeLayers()
			if d.systemRetry.fail(now) {
				log.Print("menu bar lyrics: system animation temporarily unavailable; retry scheduled")
			}
		}
		if d.showLayers(text, crop, now, position, false) {
			d.layerRetry.reset()
			d.reportBackend("manual layers")
			return true
		}
		d.removeLayers()
		if d.layerRetry.fail(now) {
			log.Print("menu bar lyrics: native layer backend temporarily unavailable; retry scheduled")
		}
	}
	// A temporary failure must never overwrite the saved user preference.
	// Backoff uses the existing refresh clock, with no additional timer.
	if d.lyricImageShown && d.animationFrame.Offset >= 0 && crop == d.animationCrop {
		return true
	}
	// The app's ordinary redraw path may also call us; cap animation image
	// creation to 30 Hz. Mode transitions and new lines draw immediately.
	if d.lyricImageShown && d.animationFrame.Offset >= 0 && now.Sub(d.lastFrameAt) < menuBarTick {
		return true
	}
	if crop.Count <= 0 {
		d.animationFailed = true
		return false
	}
	img := mbFrameImage(d.imageWidth, d.animationBase, d.animationGreen, d.animationStride, crop, plain)
	if img == 0 {
		d.animationFailed = true
		return false
	}
	defer mbSend(img, "release")
	if !d.lyricImageShown {
		mbSend(d.host, "setTitle:", mbString(""))
		mbSend(d.host, "setImagePosition:", int(1))
	}
	mbSend(d.host, "setImage:", img)
	if !d.lyricImageShown || d.shownTitle != text {
		mbSend(d.host, "setToolTip:", mbString(text))
	}
	d.lyricImageShown, d.imageShown = true, false
	d.shownTitle, d.shownSung = text, -1
	d.animationFrame, d.animationCrop, d.lastFrameAt = frame, crop, now
	d.reportBackend("image renderer")
	return true
}

func (d *menuBarLyrics) refresh() {
	if !d.live() || d.refreshing || d.menuOpen {
		return
	}
	d.refreshing = true
	defer func() { d.refreshing = false }()
	defer mbPool()()
	now := time.Now()
	settings := d.settingsKey()
	if settings.layers != d.lastSettings.layers || settings.legacy != d.lastSettings.legacy || settings.system != d.lastSettings.system {
		d.releaseAnimation()
		d.layerRetry.reset()
		d.systemRetry.reset()
		d.activeBackend = ""
	}
	d.lastSettings = settings
	d.updateLayout(now)
	if d.lastSettings.legacy {
		if d.animationText != "" {
			d.releaseAnimation()
		}
		d.timeline = menuBarTimeline{}
	}
	// Pointer tracking events stay immediate; polling is only the fallback
	// for mirrored status items. Never enumerate displays at animation rate.
	if d.pointerChecked.IsZero() || now.Sub(d.pointerChecked) >= 100*time.Millisecond {
		d.pointerChecked = now
		_, local, inBar := d.pointer()
		if !inBar || (d.wasLocal && !local) {
			d.trackingHover = false
		}
		d.wasLocal = local
		d.hover = local || d.trackingHover
	}
	p := d.a.pl
	track, playing := p.Current(), p.Playing()
	lines, loaded := p.Lyrics()
	d.lastTrack, d.lastPlaying, d.lastLoaded = track, playing, loaded
	if !d.hover || !d.showControls(track, playing) {
		var title string
		if track != nil {
			title = track.Name
		}
		position := p.Position()
		if d.a.settings.MenuBarLyricsLegacy {
			text, sung := menuBarLyricState(title, lines, loaded, position)
			d.showTitle(text, sung, track, playing, now)
			d.reportBackend("native title")
		} else {
			text, sung, elapsed := d.timeline.progress(title, lines, loaded, position)
			if !d.showAnimation(text, sung, elapsed, now, position) {
				// Known-working native title if raster creation is unavailable.
				text, sung := menuBarLyricState(title, lines, loaded, position)
				d.showTitle(text, sung, track, playing, now)
				d.reportBackend("native title")
			}
		}
	}
	if d.timer == nil {
		interval := menuBarIdleTick
		if playing && !d.hover && !d.a.settings.MenuBarLyricsLegacy && !d.animationFailed {
			interval = menuBarTick
			if d.lastSettings.system && d.layers != nil && d.layers.motion != nil && d.layers.motion.ready {
				interval = menuBarNativePoll
				m := d.layers.motion
				if m.moving {
					interval = min(interval, max(5*time.Millisecond, m.duration-now.Sub(m.started)))
				}
				if next := d.timeline.next; next > m.lastPosition {
					interval = min(interval, max(5*time.Millisecond, next-m.lastPosition))
				}
			}
		}
		// Schedule relative to the start of this frame; never queue a backlog.
		deadline := now.Add(interval)
		if interval == menuBarTick && !d.lastFrameAt.IsZero() && now.Sub(d.lastFrameAt) < menuBarTick {
			deadline = d.lastFrameAt.Add(menuBarTick)
		}
		d.timer = time.AfterFunc(max(5*time.Millisecond, time.Until(deadline)), func() {
			mygo.RunOnMain(func() {
				if !d.live() {
					return
				}
				d.timer = nil
				d.refresh()
			})
		})
	}
}
