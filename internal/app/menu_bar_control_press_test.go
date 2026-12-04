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
