package app

// A press owns its original control until release. Moving to another control
// or leaving the controls cancels the command rather than retargeting it.
type menuBarControlPress struct {
	index int
}

func (p menuBarControlPress) release(index int, visible bool) int {
	if !visible || p.index < 0 || p.index >= 4 || index != p.index {
		return -1
	}
	return p.index
}

// menuBarControlRelease records consumed mouse events, not a time-based
// debounce. Both a tracked press and an up-only action must claim a release
// before dispatching a command (especially a playback toggle).
type menuBarControlRelease struct {
	through float64
}

func (r menuBarControlRelease) seen(stamp float64) bool {
	return stamp > 0 && stamp <= r.through
}

func (r *menuBarControlRelease) claim(stamp float64, mouseUp bool, uptime float64) bool {
	if r.seen(stamp) {
		return false
	}
	// A real up event gives us its precise timestamp. A delayed down or a
	// polled release has no reliable up timestamp; use the current uptime
	// to cover the corresponding queued native action.
	if !mouseUp || stamp <= 0 {
		stamp = uptime
	}
	r.through = max(r.through, stamp)
	return true
}

// Prefer the native event edge over a snapshot of the global button state.
// A tap-to-click may have already released by the time its down callback
// runs. Treating that callback as an up would toggle twice when the real
// up callback arrives. The snapshot is only a fallback for untyped actions.
type menuBarControlEdge uint8

const (
	menuBarEdgeUnknown menuBarControlEdge = iota
	menuBarEdgeDown
	menuBarEdgeUp
)

type menuBarControlAction uint8

const (
	menuBarActionIgnore menuBarControlAction = iota
	menuBarActionBegin
	menuBarActionFinish
	menuBarActionReleaseOnly
)

func menuBarRouteControl(edge menuBarControlEdge, pressed, pending bool) menuBarControlAction {
	if edge == menuBarEdgeUnknown {
		if pressed {
			edge = menuBarEdgeDown
		} else {
			edge = menuBarEdgeUp
		}
	}
	if edge == menuBarEdgeDown {
		if pending {
			return menuBarActionIgnore
		}
		return menuBarActionBegin
	}
	if pending {
		return menuBarActionFinish
	}
	return menuBarActionReleaseOnly
}
