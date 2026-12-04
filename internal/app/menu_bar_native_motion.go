package app

import (
	"math"
	"sort"
	"time"
)

const (
	menuBarNativeHorizon = 1200 * time.Millisecond
	menuBarNativePoll    = 100 * time.Millisecond
	menuBarNativeDrift   = 80 * time.Millisecond
)

type menuBarMotionKey struct {
	At       time.Duration
	X, Sweep float64
}

// Plan a bounded portion of the current line. The player remains the clock
// authority. Sample at the existing 30 Hz target, include exact word and
// scroll boundaries, and let Core Animation interpolate between the samples.
func menuBarMotionPlan(t *menuBarTimeline, advances []float64, viewport float64, position time.Duration, moving, plain bool) []menuBarMotionKey {
	if len(advances) < 2 || viewport <= 0 {
		return nil
	}
	width := advances[len(advances)-1]
	if width <= 0 || math.IsNaN(width) || math.IsInf(width, 0) {
		return nil
	}
	duration := time.Duration(0)
	if moving {
		duration = menuBarNativeHorizon
		if t.next > position {
			duration = min(duration, t.next-position-1)
		}
	}
	at := []time.Duration{0}
	if duration > 0 {
		at = append(at, duration)
		for dt := time.Second / 30; dt < duration; dt += time.Second / 30 {
			at = append(at, dt)
		}
		add := func(dt time.Duration) {
			if dt > 0 && dt < duration {
				at = append(at, dt)
			}
		}
		if t.line != nil && !plain && !t.static {
			for i, word := range t.line.Words {
				if i >= 512 {
					break
				} // bounded even for malformed external lyrics
				add(word.Start - position)
				add(word.End - position)
				// Overlapping/zero-length words can have a discontinuity.
				add(word.End - position - 1)
			}
			add(t.end - position)
		}
		overflow := max(0.0, width-viewport)
		if overflow > 0 {
			_, _, elapsed := t.progressAt(position)
			travel := time.Duration(overflow / 28 * float64(time.Second))
			cycle := 1800*time.Millisecond + travel
			// The reset between cycles is intentional, not a reverse scroll.
			for start := -(elapsed % cycle); start <= duration; start += cycle {
				add(start + 900*time.Millisecond)
				add(start + 900*time.Millisecond + travel)
				add(start + cycle - time.Microsecond)
				add(start + cycle + time.Microsecond)
			}
		}
	}
	sort.Slice(at, func(i, j int) bool { return at[i] < at[j] })
	result := make([]menuBarMotionKey, 0, len(at))
	for _, dt := range at {
		if len(result) > 0 && result[len(result)-1].At == dt {
			continue
		}
		_, sung, elapsed := t.progressAt(position + dt)
		x := max(0.0, (viewport-width)/2) - menuBarScrollOffset(max(0.0, width-viewport), elapsed)
		sweep := 0.0
		if !plain {
			sweep = min(width, max(0.0, menuBarSweepX(advances, sung)))
		}
		result = append(result, menuBarMotionKey{dt, x, sweep})
	}
	return result
}

// Remove only collinear points, retaining bends and abrupt resets. Small
// floating-point differences are irrelevant at Retina pixel resolution.
func menuBarMotionReduce(keys []menuBarMotionKey, value func(menuBarMotionKey) float64) []menuBarMotionKey {
	if len(keys) < 3 {
		return keys
	}
	result := make([]menuBarMotionKey, 0, len(keys))
	result = append(result, keys[0])
	for i := 1; i < len(keys)-1; i++ {
		a, b, c := result[len(result)-1], keys[i], keys[i+1]
		ratio := float64(b.At-a.At) / float64(c.At-a.At)
		if math.Abs(value(b)-(value(a)+(value(c)-value(a))*ratio)) > 0.0001 {
			result = append(result, b)
		}
	}
	return append(result, keys[len(keys)-1])
}

// A paused or stalled clock never extrapolates. Re-anchor after a seek,
// drift, line change, or end of the bounded plan.
func menuBarMotionNeedsPlan(ready, wasMoving, moving bool, anchor, position, elapsed, duration time.Duration) bool {
	if !ready || wasMoving != moving {
		return true
	}
	if !moving {
		return position != anchor
	}
	expected := anchor + min(max(0, elapsed), duration)
	drift := position - expected
	return elapsed >= duration || drift > menuBarNativeDrift || drift < -menuBarNativeDrift
}
