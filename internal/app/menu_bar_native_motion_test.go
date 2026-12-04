package app

import (
	"lilt/internal/lyrics"
	"math"
	"testing"
	"time"
)

func TestMenuBarNativeMotionPlan(t *testing.T) {
	lines := []lyrics.Line{{At: time.Second, End: 3 * time.Second, Text: "你好", Words: []lyrics.Word{{Text: "你", Start: time.Second, End: 1500 * time.Millisecond}, {Text: "好", Start: 2 * time.Second, End: 3 * time.Second}}}, {At: 3 * time.Second, End: 5 * time.Second, Text: "下一句"}}
	var timeline menuBarTimeline
	pos := 1400 * time.Millisecond
	timeline.progress("title", lines, true, pos)
	keys := menuBarMotionPlan(&timeline, []float64{0, 10, 30}, 40, pos, true, false)
	if len(keys) < 2 || keys[0].At != 0 || keys[len(keys)-1].At != menuBarNativeHorizon {
		t.Fatal(keys)
	}
	if math.Abs(keys[0].Sweep-8) > 1e-5 || keys[0].X != 5 {
		t.Fatal(keys[0])
	}
	for i, k := range keys {
		if k.Sweep < 0 || k.Sweep > 30 || k.X != 5 || (i > 0 && k.At <= keys[i-1].At) {
			t.Fatal(k)
		}
		_, s, _ := timeline.progressAt(pos + k.At)
		if math.Abs(k.Sweep-menuBarSweepX([]float64{0, 10, 30}, s)) > 1e-6 {
			t.Fatal(k)
		}
	}
	var foundEnd, foundStart bool
	for _, k := range keys {
		if k.At == 100*time.Millisecond && k.Sweep == 10 {
			foundEnd = true
		}
		if k.At == 600*time.Millisecond && k.Sweep == 10 {
			foundStart = true
		}
	}
	if !foundEnd || !foundStart {
		t.Fatal("word boundaries missing", keys)
	}
	pos = 2900 * time.Millisecond
	timeline.progress("title", lines, true, pos)
	keys = menuBarMotionPlan(&timeline, []float64{0, 10, 30}, 20, pos, true, false)
	if keys[len(keys)-1].At != 100*time.Millisecond-1 {
		t.Fatal("crossed line boundary", keys)
	}
	for _, plain := range []bool{true, false} {
		keys = menuBarMotionPlan(&timeline, []float64{0, 10, 30}, 20, pos, false, plain)
		if len(keys) != 1 || keys[0].At != 0 || (plain && keys[0].Sweep != 0) {
			t.Fatal(keys)
		}
	}
	timeline.progress("title", lines, true, 900*time.Millisecond)
	keys = menuBarMotionPlan(&timeline, []float64{0, 30}, 40, 900*time.Millisecond, true, false)
	if keys[len(keys)-1].At != 100*time.Millisecond-1 {
		t.Fatal("intro crosses first lyric", keys)
	}
}

func TestMenuBarNativeScrollReset(t *testing.T) {
	var timeline menuBarTimeline
	timeline.progress("long", nil, false, 3700*time.Millisecond)
	keys := menuBarMotionPlan(&timeline, []float64{0, 100}, 44, 3700*time.Millisecond, true, true)
	keys = menuBarMotionReduce(keys, func(k menuBarMotionKey) float64 { return k.X })
	var reset bool
	for i, k := range keys {
		if k.Sweep != 0 || k.X > 0 || k.X < -56 {
			t.Fatal(k)
		}
		if i > 0 && k.X-keys[i-1].X > 50 && k.At-keys[i-1].At <= 3*time.Microsecond {
			reset = true
		}
	}
	if !reset {
		t.Fatal("scroll reset smeared", keys)
	}
}

func TestMenuBarNativeMotionClock(t *testing.T) {
	const anchor = 10 * time.Second
	for _, c := range []struct {
		ready, was, moving          bool
		position, elapsed, duration time.Duration
		want                        bool
	}{
		{true, true, true, anchor + 100*time.Millisecond, 100 * time.Millisecond, time.Second, false},
		{true, true, true, anchor + 175*time.Millisecond, 100 * time.Millisecond, time.Second, false},
		{true, true, true, anchor + 181*time.Millisecond, 100 * time.Millisecond, time.Second, true},
		{true, true, true, anchor - 2*time.Second, 100 * time.Millisecond, time.Second, true},
		{true, true, true, anchor + time.Second, time.Second, time.Second, true},
		{true, true, false, anchor, 100 * time.Millisecond, time.Second, true},
		{true, false, false, anchor, 100 * time.Millisecond, 0, false},
		{true, false, false, anchor + time.Millisecond, 100 * time.Millisecond, 0, true},
		{true, false, true, anchor, 100 * time.Millisecond, 0, true},
		{false, false, false, anchor, 0, 0, true},
	} {
		if got := menuBarMotionNeedsPlan(c.ready, c.was, c.moving, anchor, c.position, c.elapsed, c.duration); got != c.want {
			t.Fatal(c, got)
		}
	}
}

func TestMenuBarNativeReduce(t *testing.T) {
	keys := []menuBarMotionKey{{0, 0, 0}, {time.Second, 1, 5}, {2 * time.Second, 2, 10}, {3 * time.Second, 3, 10}, {4 * time.Second, 4, 10}}
	if got := menuBarMotionReduce(keys, func(k menuBarMotionKey) float64 { return k.X }); len(got) != 2 {
		t.Fatal(got)
	}
	if got := menuBarMotionReduce(keys, func(k menuBarMotionKey) float64 { return k.Sweep }); len(got) != 3 || got[1].At != 2*time.Second {
		t.Fatal(got)
	}
}
