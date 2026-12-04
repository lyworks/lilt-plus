package app

import (
	"math"
	"testing"
	"time"

	"lilt/internal/lyrics"
)

func TestMenuBarLyricText(t *testing.T) {
	lines := []lyrics.Line{
		{At: 2 * time.Second, Text: "第一句"},
		{At: 5 * time.Second, Text: "  第二句\n歌词  "},
		{At: 9 * time.Second, Text: "  "},
	}
	for _, tc := range []struct {
		name, title string
		loaded      bool
		pos         time.Duration
		want        string
	}{
		{"no-song", "", false, 0, "Lilt Plus · 听我想听"},
		{"loading", "歌曲", false, 7 * time.Second, "歌曲"},
		{"intro", "歌曲", true, time.Second, "歌曲"},
		{"first", "歌曲", true, 2 * time.Second, "第一句"},
		{"gap", "歌曲", true, 4 * time.Second, "第一句"},
		{"exact-next", "歌曲", true, 5 * time.Second, "第二句 歌词"},
		{"blank-line", "歌曲", true, 9 * time.Second, "歌曲"},
		{"seek-back", "歌曲", true, 3 * time.Second, "第一句"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := menuBarLyricText(tc.title, lines, tc.loaded, tc.pos); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
	if got := menuBarLyricText("纯音乐", nil, true, time.Minute); got != "纯音乐" {
		t.Fatal(got)
	}
}

func TestMenuBarScrollOffset(t *testing.T) {
	for _, tc := range []struct {
		overflow float64
		elapsed  time.Duration
		want     float64
	}{
		{0, time.Second, 0},
		{56, -time.Second, 0},
		{56, 500 * time.Millisecond, 0},
		{56, 1400 * time.Millisecond, 14},
		{56, 2900 * time.Millisecond, 56},
		{56, 3400 * time.Millisecond, 56},
		{56, 3900 * time.Millisecond, 0},
	} {
		if got := menuBarScrollOffset(tc.overflow, tc.elapsed); math.Abs(got-tc.want) > 1e-8 {
			t.Fatalf("overflow %v elapsed %v: got %v want %v", tc.overflow, tc.elapsed, got, tc.want)
		}
	}
}

func TestMenuBarTitleFrames(t *testing.T) {
	measure := func(s string) float64 { return float64(len([]rune(s))) * 10 }
	for _, tc := range []struct {
		text  string
		width float64
		want  []string
	}{
		{"短句", 30, []string{"短句"}},
		{"歌词测试长句", 30, []string{"歌词测", "词测试", "测试长", "试长句"}},
		{"abcde", 20, []string{"ab", "bc", "cd", "de"}},
		{"", 30, []string{"Lilt Plus"}},
	} {
		got := menuBarTitleFrames(tc.text, tc.width, measure)
		if len(got) != len(tc.want) {
			t.Fatalf("%q: got %v want %v", tc.text, got, tc.want)
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Fatalf("%q: got %v want %v", tc.text, got, tc.want)
			}
		}
	}
	for _, elapsed := range []time.Duration{0, time.Second, 2 * time.Second, 10 * time.Second, time.Hour} {
		if i := menuBarTitleFrameIndex(4, elapsed, true); i < 0 || i >= 4 {
			t.Fatal(i)
		}
		if i := menuBarTitleFrameIndex(4, elapsed, false); i != 0 {
			t.Fatal(i)
		}
	}
}

func TestMenuBarControlIndex(t *testing.T) {
	for _, tc := range []struct {
		x    float64
		want int
	}{
		{0, -1}, {7.9, -1}, {8, 0}, {26, 0}, {44, 1}, {62, 1}, {80, 2}, {98, 2}, {116, 3}, {134, 3}, {151.9, 3}, {152, -1}, {160, -1},
	} {
		if got := menuBarControlIndex(tc.x, 160, 144); got != tc.want {
			t.Fatalf("x=%v got %v want %v", tc.x, got, tc.want)
		}
	}
}

func TestMenuBarSweepRealTiming(t *testing.T) {
	lines := lyrics.Build("", "", "[1000,4000]你(1000,800)好(2000,500) world(3000,1000)😊(4200,800)")
	for _, tc := range []struct {
		ms   int
		text string
		sung int
	}{
		{500, "title", 0}, {1000, "你好 world😊", 0}, {1799, "你好 world😊", 0},
		{1800, "你好 world😊", 1}, {1999, "你好 world😊", 1}, {2500, "你好 world😊", 2},
		{3500, "你好 world😊", 5}, {4000, "你好 world😊", 8}, {5000, "你好 world😊", 9},
		{2000, "你好 world😊", 1}, // seek backwards
	} {
		text, sung := menuBarLyricState("title", lines, true, time.Duration(tc.ms)*time.Millisecond)
		if text != tc.text || sung != tc.sung {
			t.Errorf("%dms got %q %d want %q %d", tc.ms, text, sung, tc.text, tc.sung)
		}
	}
}

func TestMenuBarSweepFallback(t *testing.T) {
	lines := []lyrics.Line{{At: time.Second, End: 5 * time.Second, Text: "一 二三"}}
	for _, tc := range []struct {
		pos  time.Duration
		want int
	}{{0, 0}, {time.Second, 0}, {3 * time.Second, 2}, {6 * time.Second, 4}} {
		_, sung := menuBarLyricState("title", lines, true, tc.pos)
		if sung != tc.want {
			t.Errorf("%v: got %d want %d", tc.pos, sung, tc.want)
		}
	}
	for _, tc := range []string{"作词：某人", "此歌曲为没有填词的纯音乐", "   "} {
		_, sung := menuBarLyricState("title", []lyrics.Line{{Text: tc, End: time.Second}}, true, 2*time.Second)
		if sung != 0 {
			t.Errorf("%q: unexpected color %d", tc, sung)
		}
	}
	lrc := lyrics.Build("[00:01]一二三四\n[00:05]下一句", "", "")
	_, sung := menuBarLyricState("title", lrc, true, 3*time.Second)
	if sung != 2 {
		t.Errorf("estimated word timing got %d", sung)
	}
	_, sung = menuBarLyricState("title", lrc, true, 6*time.Second)
	if sung >= 4 {
		t.Errorf("new line failed to reset: %d", sung)
	}
}

func TestMenuBarSweepScrollAndLayout(t *testing.T) {
	for _, tc := range []struct {
		frame             string
		index, sung, want int
	}{
		{"二三四", 1, 0, 0}, {"二三四", 1, 1, 0}, {"二三四", 1, 2, 1}, {"二三四", 1, 4, 3}, {"😊字", 4, 12, 2},
	} {
		if got := menuBarVisibleSung(tc.frame, tc.index, tc.sung); got != tc.want {
			t.Errorf("%+v got %d", tc, got)
		}
	}
	for _, tc := range []struct {
		pref         int
		screen, want float64
	}{{0, 1280, 104}, {0, 1512, 128}, {0, 1728, 160}, {0, 0, 160}, {200, 1280, 200}, {104, 1920, 104}, {-1, 1440, 104}} {
		if got := menuBarWidth(tc.pref, tc.screen); got != tc.want {
			t.Errorf("%+v got %v", tc, got)
		}
	}
	for _, size := range []int{0, 9, 17, -1} {
		if menuBarFontSize(size) != 0 {
			t.Fatal(size)
		}
	}
	for size := 10; size <= 16; size++ {
		if menuBarFontSize(size) != float64(size) {
			t.Fatal(size)
		}
	}
	for _, width := range []float64{104, 128, 160, 200} {
		for i := 0; i < 4; i++ {
			x := 8 + (float64(i)+0.5)*(width-16)/4
			if got := menuBarControlIndex(x, width, width-16); got != i {
				t.Fatalf("width %v button %d got %d", width, i, got)
			}
		}
	}
}

func TestMenuBarSmoothProgress(t *testing.T) {
	lines := lyrics.Build("", "", "[1000,4000]你(1000,800)好(2000,500) world(3000,1000)😊(4200,800)")
	for _, tc := range []struct {
		ms   int
		want float64
	}{{1000, 0}, {1200, .25}, {1400, .5}, {1800, 1}, {1900, 1}, {2250, 1.5}, {3500, 5}, {3800, 6.8}, {4500, 8.375}, {5000, 9}, {1400, .5}} {
		text, sung, elapsed := menuBarSmoothProgress("title", lines, true, time.Duration(tc.ms)*time.Millisecond)
		if text != "你好 world😊" || math.Abs(sung-tc.want) > 1e-5 || elapsed != time.Duration(tc.ms-1000)*time.Millisecond {
			t.Errorf("%dms: %q %.4f %s; want %.4f", tc.ms, text, sung, elapsed, tc.want)
		}
	}
	// Whitespace normalization must not advance over invisible leading or
	// trailing spaces, and repeated internal spaces count only once.
	for _, tc := range []struct {
		raw        string
		sung, want float64
	}{
		{"  你  好  ", 1.5, 0}, {"  你  好  ", 2.5, .5}, {"  你  好  ", 3.5, 1.5}, {"  你  好  ", 4.5, 2}, {"  你  好  ", 5.5, 2.5}, {"  你  好  ", 8, 3},
	} {
		if got := menuBarNormalizedProgress([]rune(tc.raw), tc.sung); math.Abs(got-tc.want) > 1e-8 {
			t.Errorf("%+v: %v", tc, got)
		}
	}
	lrc := []lyrics.Line{{At: time.Second, End: 5 * time.Second, Text: "一二三四"}, {At: 5 * time.Second, End: 9 * time.Second, Text: "一二三四"}}
	_, sung, elapsed := menuBarSmoothProgress("title", lrc, true, 2250*time.Millisecond)
	if sung != 1.25 || elapsed != 1250*time.Millisecond {
		t.Fatalf("LRC %.3f %s", sung, elapsed)
	}
	_, sung, elapsed = menuBarSmoothProgress("title", lrc, true, 5500*time.Millisecond)
	if sung != .5 || elapsed != 500*time.Millisecond {
		t.Fatalf("repeated line %.3f %s", sung, elapsed)
	}
	for _, text := range []string{"作词：某人", "此歌曲为没有填词的纯音乐"} {
		_, sung, _ := menuBarSmoothProgress("title", []lyrics.Line{{Text: text, End: time.Second}}, true, time.Second)
		if sung != 0 {
			t.Errorf("credit/instrumental %q %.3f", text, sung)
		}
	}
}

func TestMenuBarAnimationGeometry(t *testing.T) {
	advances := []float64{0, 8, 20, 31, 45.2, 60.1}
	if x := menuBarSweepX(advances, 1.5); x != 14 {
		t.Fatal(x)
	}
	if x := menuBarSweepX(advances, -1); x != 0 {
		t.Fatal(x)
	}
	if x := menuBarSweepX(advances, 100); x != 60.1 {
		t.Fatal(x)
	}
	if got := menuBarAnimationGeometry(advances, 100, 1.5, time.Second, false); got != (menuBarAnimationFrame{0, 14}) {
		t.Fatal(got)
	}
	if got := menuBarAnimationGeometry(advances, 100, 100, time.Second, false); got != (menuBarAnimationFrame{0, 60.1}) {
		t.Fatal(got)
	}
	if got := menuBarAnimationGeometry(advances, 30, 2, 1400*time.Millisecond, false); got != (menuBarAnimationFrame{14, 6}) {
		t.Fatal(got)
	}
	if got := menuBarAnimationGeometry(advances, 30, 1, 1400*time.Millisecond, false); got != (menuBarAnimationFrame{14, 0}) {
		t.Fatal(got)
	}
	if got := menuBarAnimationGeometry(advances, 30, 4, 1400*time.Millisecond, true); got != (menuBarAnimationFrame{14, 0}) {
		t.Fatal(got)
	}
	// Motion at 30 Hz is sub-character and about 0.93 pt per frame.
	prev := menuBarAnimationGeometry(advances, 30, 3, 1000*time.Millisecond, false)
	for i := 1; i <= 20; i++ {
		at := time.Second + time.Duration(i)*time.Second/30
		got := menuBarAnimationGeometry(advances, 30, 3, at, false)
		if delta := got.Offset - prev.Offset; delta < 0.5 || delta > 1.5 {
			t.Fatalf("frame %d delta %v", i, delta)
		}
		// A paused position always yields exactly the same frame.
		if frozen := menuBarAnimationGeometry(advances, 30, 3, at, false); frozen != got {
			t.Fatal(frozen, got)
		}
		prev = got
	}
	// Clamp the terminal frame exactly, even with non-half-point widths.
	got := menuBarAnimationGeometry(advances, 30, 5, 2100*time.Millisecond, false)
	if math.Abs(got.Offset-30.1) > 1e-8 || math.Abs(got.Sweep-30) > 1e-8 {
		t.Fatal(got)
	}
}
