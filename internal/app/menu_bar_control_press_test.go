package app

import "testing"

func TestMenuBarControlPressRelease(t *testing.T) {
	for _, tc := range []struct {
		name       string
		start, end int
		visible    bool
		want       int
	}{
		{"previous", 0, 0, true, 0},
		{"pause", 1, 1, true, 1},
		{"next", 2, 2, true, 2},
		{"favorite", 3, 3, true, 3},
		{"drag to another control", 0, 1, true, -1},
		{"drag outside", 0, 0, false, -1},
		{"release in margin", 0, -1, true, -1},
		{"press in margin", -1, 0, true, -1},
		{"invalid index", 4, 4, true, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := (menuBarControlPress{index: tc.start}).release(tc.end, tc.visible); got != tc.want {
				t.Fatalf("release = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestMenuBarControlReleaseDeduplicatesUpOnly(t *testing.T) {
	var r menuBarControlRelease
	playing := true
	toggle := func(stamp, now float64) {
		if r.claim(stamp, true, now) {
			playing = !playing
		}
	}
	toggle(10, 10.01)
	toggle(10, 10.02) // AppKit repeats the same action.
	if playing {
		t.Fatal("one click must pause exactly once")
	}
	toggle(10.015, 10.03) // a new click, even before the previous callback returned
	if !playing {
		t.Fatal("a distinct rapid click must resume")
	}
}

func TestMenuBarControlReleaseDeduplicatesPolledAndDelayedDown(t *testing.T) {
	for _, stamp := range []float64{0, 20} { // timer or a down delivered after release
		var r menuBarControlRelease
		if !r.claim(stamp, false, 20.04) {
			t.Fatal("first release must be accepted")
		}
		if r.claim(20.03, true, 20.05) {
			t.Fatal("queued native up must not dispatch a second action")
		}
		if !r.claim(20.06, true, 20.07) {
			t.Fatal("next release must be accepted")
		}
	}
}

func TestMenuBarControlNativeEdgePriority(t *testing.T) {
	for _, tc := range []struct {
		name             string
		edge             menuBarControlEdge
		pressed, pending bool
		want             menuBarControlAction
	}{
		{"fast tap down already released", menuBarEdgeDown, false, false, menuBarActionBegin},
		{"physical down", menuBarEdgeDown, true, false, menuBarActionBegin},
		{"duplicate down while pending", menuBarEdgeDown, false, true, menuBarActionIgnore},
		{"native up even if global state lags", menuBarEdgeUp, true, true, menuBarActionFinish},
		{"normal up", menuBarEdgeUp, false, true, menuBarActionFinish},
		{"up-only action", menuBarEdgeUp, false, false, menuBarActionReleaseOnly},
		{"untyped down fallback", menuBarEdgeUnknown, true, false, menuBarActionBegin},
		{"untyped release fallback", menuBarEdgeUnknown, false, true, menuBarActionFinish},
		{"untyped release only", menuBarEdgeUnknown, false, false, menuBarActionReleaseOnly},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := menuBarRouteControl(tc.edge, tc.pressed, tc.pending); got != tc.want {
				t.Fatalf("route = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestMenuBarControlAllFourTapOnce(t *testing.T) {
	for index := 0; index < 4; index++ {
		var release menuBarControlRelease
		var press *menuBarControlPress
		count := 0
		click := func(edge menuBarControlEdge, stamp float64, pressed bool) {
			if release.seen(stamp) {
				return
			}
			switch menuBarRouteControl(edge, pressed, press != nil) {
			case menuBarActionBegin:
				press = &menuBarControlPress{index: index}
			case menuBarActionFinish:
				p := press
				press = nil
				if release.claim(stamp, edge == menuBarEdgeUp, stamp+.01) && p.release(index, true) == index {
					count++
				}
			case menuBarActionReleaseOnly:
				if release.claim(stamp, edge == menuBarEdgeUp, stamp+.01) {
					count++
				}
			}
		}
		click(menuBarEdgeDown, 10, false) // queued touchpad tap
		click(menuBarEdgeDown, 10, false) // duplicate down
		if count != 0 {
			t.Fatalf("control %d dispatched before release", index)
		}
		click(menuBarEdgeUp, 10.001, false)
		click(menuBarEdgeUp, 10.001, false)
		click(menuBarEdgeDown, 10, false) // late duplicate down
		if count != 1 || press != nil {
			t.Fatalf("control %d: first tap dispatched %d times", index, count)
		}
		click(menuBarEdgeDown, 10.002, false)
		click(menuBarEdgeUp, 10.003, true)
		if count != 2 || press != nil {
			t.Fatalf("control %d: second tap dispatched %d total times", index, count)
		}
	}
}
