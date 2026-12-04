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
