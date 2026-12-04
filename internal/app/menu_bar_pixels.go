package app

import "math"

// Rasterize at Retina resolution. Geometry is already quantized to half a
// logical point, so a moving sweep/scroll maps directly to physical pixels.
const menuBarRasterScale = 2
const menuBarRasterHeight = 22

// A crop describes the complete visible image in pixels. Both strips have
// identical dimensions and pixel format. No resampling or alpha blending is
// needed: each destination pixel comes from exactly one of the two strips.
type menuBarPixelCrop struct{ Source, Destination, Count, Green int }

func menuBarCrop(viewport, width float64, frame menuBarAnimationFrame) menuBarPixelCrop {
	px := func(n float64) int { return int(math.Round(n * menuBarRasterScale)) }
	view := max(0, px(viewport))
	src := max(0, px(frame.Offset))
	dst := min(view, max(0, px((viewport-width)/2)))
	count := min(view-dst, max(0, px(width)-src))
	return menuBarPixelCrop{src, dst, count, min(count, max(0, px(frame.Sweep)))}
}

// dst is owned by a newly allocated native bitmap; the source strips are
// immutable Go-owned bytes. No native image already handed to AppKit is
// ever mutated (its backing storage may still be in use by the compositor).
// All strides are bytes per row; padding is cleared along with the margins.
func menuBarCopyPixels(dst []byte, dstStride int, base, green []byte, srcStride, height int, crop menuBarPixelCrop) bool {
	if height <= 0 || dstStride <= 0 || srcStride <= 0 || height > len(dst)/dstStride || height > len(base)/srcStride || crop.Source < 0 || crop.Destination < 0 || crop.Count < 0 || crop.Green < 0 || crop.Green > crop.Count || crop.Source > srcStride/4-crop.Count || crop.Destination > dstStride/4-crop.Count || (crop.Green > 0 && height > len(green)/srcStride) {
		return false
	}
	clear(dst[:height*dstStride])
	for y := 0; y < height; y++ {
		s := y*srcStride + 4*crop.Source
		d := y*dstStride + 4*crop.Destination
		g, n := 4*crop.Green, 4*crop.Count
		if g > 0 {
			copy(dst[d:d+g], green[s:s+g])
		}
		copy(dst[d+g:d+n], base[s+g:s+n])
	}
	return true
}

// Two adjacent layer slices reproduce the bitmap renderer exactly. Cropping
// the already-rasterized strips avoids double alpha compositing at the sweep
// frontier. The source geometry is in normalized CALayer contentsRect units.
type menuBarLayerSlice struct {
	X, Width, SourceX, SourceWidth float64
}

func menuBarLayerSlices(crop menuBarPixelCrop, sourcePixels, viewportPixels int) (base, green menuBarLayerSlice, ok bool) {
	if sourcePixels <= 0 || viewportPixels <= 0 || crop.Count <= 0 || crop.Source < 0 || crop.Destination < 0 || crop.Green < 0 || crop.Green > crop.Count || crop.Source > sourcePixels-crop.Count || crop.Destination > viewportPixels-crop.Count {
		return base, green, false
	}
	slice := func(start, count int) menuBarLayerSlice {
		return menuBarLayerSlice{
			X:           float64(crop.Destination+start) / menuBarRasterScale,
			Width:       float64(count) / menuBarRasterScale,
			SourceX:     float64(crop.Source+start) / float64(sourcePixels),
			SourceWidth: float64(count) / float64(sourcePixels),
		}
	}
	return slice(crop.Green, crop.Count-crop.Green), slice(0, crop.Green), true
}
