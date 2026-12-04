package app

import (
	"bytes"
	"math"
	"testing"
	"time"

	"lilt/internal/lyrics"
)

func TestMenuBarPixelCrop(t *testing.T) {
	for _, tc := range []struct {
		viewport, width float64
		frame           menuBarAnimationFrame
		want            menuBarPixelCrop
	}{
		{100, 60, menuBarAnimationFrame{0, 12.5}, menuBarPixelCrop{0, 40, 120, 25}},
		{30, 60, menuBarAnimationFrame{14, 6}, menuBarPixelCrop{28, 0, 60, 12}},
		{30, 60.1, menuBarAnimationFrame{30.1, 30}, menuBarPixelCrop{60, 0, 60, 60}},
		{30, 60, menuBarAnimationFrame{14, 0}, menuBarPixelCrop{28, 0, 60, 0}},
		{30, 10.3, menuBarAnimationFrame{0, 99}, menuBarPixelCrop{0, 20, 21, 21}},
	} {
		if got := menuBarCrop(tc.viewport, tc.width, tc.frame); got != tc.want {
			t.Errorf("%+v: got %+v", tc, got)
		}
	}
}

func TestMenuBarCopyPixels(t *testing.T) {
	// Two rows, padded strides, different colors and alpha in each pixel.
	base := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 99, 99, 99, 99,
		21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 99, 99, 99, 99}
	green := bytes.Repeat([]byte{80, 81, 82, 83}, 10)
	dst := bytes.Repeat([]byte{255}, 48)
	crop := menuBarPixelCrop{1, 1, 3, 2}
	if !menuBarCopyPixels(dst, 24, base, green, 20, 2, crop) {
		t.Fatal("valid crop rejected")
	}
	want := []byte{0, 0, 0, 0, 80, 81, 82, 83, 80, 81, 82, 83, 13, 14, 15, 16, 0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 80, 81, 82, 83, 80, 81, 82, 83, 33, 34, 35, 36, 0, 0, 0, 0, 0, 0, 0, 0}
	if !bytes.Equal(dst, want) {
		t.Fatalf("got %v want %v", dst, want)
	}
	crop.Green = 0
	if !menuBarCopyPixels(dst, 24, base, nil, 20, 2, crop) || !bytes.Equal(dst[4:16], base[4:16]) {
		t.Fatal("plain crop failed")
	}
	for _, bad := range []menuBarPixelCrop{{-1, 0, 1, 0}, {0, -1, 1, 0}, {0, 0, 6, 0}, {0, 0, 2, 3}, {4, 0, 2, 0}, {0, 5, 2, 0}, {0, 0, 1, 1}} {
		if menuBarCopyPixels(dst, 24, base, nil, 20, 2, bad) {
			t.Fatalf("invalid crop accepted: %+v", bad)
		}
	}
	if menuBarCopyPixels(dst[:10], 24, base, nil, 20, 2, crop) {
		t.Fatal("short destination accepted")
	}
}

func TestMenuBarTimelineCacheTransitions(t *testing.T) {
	lines := lyrics.Build("", "", "[1000,4000]你(1000,800)好(2000,500) world(3000,1000)😊(4200,800)")
	var cache menuBarTimeline
	for _, ms := range []int{0, 1000, 1200, 2250, 3500, 4500, 5000, 1200, 0, 2250} {
		pos := time.Duration(ms) * time.Millisecond
		a, b, c := cache.progress("title", lines, true, pos)
		x, y, z := menuBarSmoothProgress("title", lines, true, pos)
		if a != x || math.Abs(b-y) > 1e-8 || c != z {
			t.Fatalf("seek %d: %q %v %s vs %q %v %s", ms, a, b, c, x, y, z)
		}
	}
	if text, sung, _ := cache.progress("new", nil, false, time.Second); text != "new" || sung != 0 {
		t.Fatal(text, sung)
	}
	other := []lyrics.Line{{At: 0, End: 4 * time.Second, Text: "一二三四"}, {At: 4 * time.Second, End: 8 * time.Second, Text: "一二三四"}}
	if _, sung, _ := cache.progress("new", other, true, 5*time.Second); sung != 1 {
		t.Fatal(sung)
	}
	if _, sung, _ := cache.progress("new", other, true, 3*time.Second); sung != 3 {
		t.Fatal(sung)
	}
	if a := testing.AllocsPerRun(1000, func() { cache.progress("new", other, true, 3*time.Second) }); a != 0 {
		t.Fatalf("hot timeline allocates: %v", a)
	}
	cache.progress("title", lines, true, 2250*time.Millisecond)
	if a := testing.AllocsPerRun(1000, func() { cache.progress("title", lines, true, 2250*time.Millisecond) }); a != 0 {
		t.Fatalf("word-timed timeline allocates: %v", a)
	}
}

func BenchmarkMenuBarPixelFrame(b *testing.B) {
	const h = 44
	const srcStride = 1200 * 4
	const dstStride = 288 * 4
	base, green, dst := make([]byte, srcStride*h), make([]byte, srcStride*h), make([]byte, dstStride*h)
	crop := menuBarPixelCrop{50, 0, 288, 120}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if !menuBarCopyPixels(dst, dstStride, base, green, srcStride, h, crop) {
			b.Fatal("crop failed")
		}
	}
}
