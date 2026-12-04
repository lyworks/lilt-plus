package app

import (
	"math"
	"testing"
)

func TestMenuBarLayerSlicesMatchBitmap(t *testing.T) {
	// Every possible split of a small viewport, including scroll offsets,
	// centering, wholly green, wholly plain, and empty suffix/prefix.
	const source, viewport = 17, 11
	for src := 0; src < source; src++ {
		for dst := 0; dst < viewport; dst++ {
			for n := 1; n <= min(source-src, viewport-dst); n++ {
				for green := 0; green <= n; green++ {
					crop := menuBarPixelCrop{src, dst, n, green}
					base, prefix, ok := menuBarLayerSlices(crop, source, viewport)
					if !ok {
						t.Fatal(crop)
					}
					// Reconstruct the source pixel indices for each color.
					got := make([]int, viewport)
					for i, s := range []menuBarLayerSlice{base, prefix} {
						x := int(math.Round(s.X * menuBarRasterScale))
						w := int(math.Round(s.Width * menuBarRasterScale))
						from := int(math.Round(s.SourceX * source))
						if int(math.Round(s.SourceWidth*source)) != w {
							t.Fatal(s)
						}
						for j := 0; j < w; j++ {
							if got[x+j] != 0 {
								t.Fatal("overlapping layers", crop)
							}
							got[x+j] = (i+1)*100 + from + j
						}
					}
					for j, pixel := range got {
						want := 0
						if j >= dst && j < dst+n {
							want = 100 + src + j - dst
							if j < dst+green {
								want += 100
							}
						}
						if pixel != want {
							t.Fatalf("crop %+v at %d: %d != %d", crop, j, pixel, want)
						}
					}
				}
			}
		}
	}
}

func TestMenuBarLayerSlicesInvalid(t *testing.T) {
	for _, crop := range []menuBarPixelCrop{{-1, 0, 1, 0}, {0, -1, 1, 0}, {0, 0, 0, 0}, {0, 0, 3, 4}, {0, 0, 3, -1}, {8, 0, 3, 0}, {0, 8, 3, 0}} {
		if _, _, ok := menuBarLayerSlices(crop, 10, 10); ok {
			t.Fatal(crop)
		}
	}
	if _, _, ok := menuBarLayerSlices(menuBarPixelCrop{0, 0, 1, 0}, 0, 10); ok {
		t.Fatal("zero source")
	}
}
