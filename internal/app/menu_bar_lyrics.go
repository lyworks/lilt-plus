package app

import (
	"math"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"lilt/internal/lyrics"
)

// Use the player's original lyric timeline, not a second playback clock.
func menuBarLyricText(title string, lines []lyrics.Line, loaded bool, position time.Duration) string {
	if loaded {
		if i := lyrics.Index(lines, position); i >= 0 {
			if text := strings.Join(strings.Fields(lines[i].Text), " "); text != "" {
				return text
			}
		}
	}
	if title = strings.TrimSpace(title); title != "" {
		return title
	}
	return "Lilt Plus · 听我想听"
}

// menuBarLyricState returns the visible line and the number of fully sung
// Unicode code points in its normalized text. Real QRC/YRC timings take
// precedence; plain LRC uses the existing estimated word timings where possible.
func menuBarLyricState(title string, lines []lyrics.Line, loaded bool, position time.Duration) (string, int) {
	text := menuBarLyricText(title, lines, loaded, position)
	if !loaded {
		return text, 0
	}
	i := lyrics.Index(lines, position)
	if i < 0 {
		return text, 0
	}
	line := lines[i]
	if strings.Join(strings.Fields(line.Text), " ") == "" || lyrics.IsCredit(line.Text) || lyrics.IsInstrumental(line.Text) {
		return text, 0
	}
	var raw, prefix strings.Builder
	for _, word := range line.Words {
		raw.WriteString(word.Text)
	}
	if len(line.Words) > 0 && strings.Join(strings.Fields(raw.String()), " ") == text {
		for _, word := range line.Words {
			runes := []rune(word.Text)
			n := int(math.Floor(float64(word.Progress(position)) * float64(len(runes))))
			n = min(len(runes), max(0, n))
			prefix.WriteString(string(runes[:n]))
			if n < len(runes) {
				break
			}
		}
		return text, len([]rune(strings.Join(strings.Fields(prefix.String()), " ")))
	}
	// Do not invent precise timing if the source has no usable word data.
	end := line.End
	if end <= line.At && i+1 < len(lines) {
		end = lines[i+1].At
	}
	if end <= line.At {
		return text, 0
	}
	progress := min(1.0, max(0.0, float64(position-line.At)/float64(end-line.At)))
	return text, int(progress * float64(len([]rune(text))))
}

// Each existing scroll frame starts one rune after the previous frame.
// Translate the full line's progress into the visible frame's local prefix.
func menuBarVisibleSung(frame string, index, sung int) int {
	return min(len([]rune(frame)), max(0, sung-index))
}

// Width is in logical points, not physical pixels or a model's diagonal.
// Keep manual choices fixed; automatic sizing is deliberately conservative.
func menuBarWidth(preference int, screenWidth float64) float64 {
	switch preference {
	case 104, 128, 160, 200:
		return float64(preference)
	}
	if screenWidth > 0 && screenWidth < 1500 {
		return 104
	}
	if screenWidth > 0 && screenWidth < 1700 {
		return 128
	}
	return 160
}

func menuBarFontSize(preference int) float64 {
	switch preference {
	case 10, 11, 12, 13, 14, 15, 16:
		return float64(preference)
	}
	return 0 // native system menu bar font
}

// Scroll only overflowing text, at a constant rate, with a reading pause
// at each end. The menu bar item's width itself never changes.
func menuBarScrollOffset(overflow float64, elapsed time.Duration) float64 {
	if overflow <= 0 || elapsed <= 0 {
		return 0
	}
	const pause = 0.9
	const speed = 28.0 // points per second
	travel := overflow / speed
	phase := math.Mod(elapsed.Seconds(), 2*pause+travel)
	return math.Min(overflow, math.Max(0, phase-pause)*speed)
}

// Native titles are clipped by AppKit, so scroll using measured, whole-rune
// windows instead of moving a custom text view that the OS may not mirror.
func menuBarTitleFrames(text string, width float64, measure func(string) float64) []string {
	runes := []rune(text)
	if len(runes) == 0 {
		return []string{"Lilt Plus"}
	}
	if len(runes) > 256 {
		runes = runes[:256]
	}
	frames := make([]string, 0, 8)
	for start := 0; start < len(runes); start++ {
		end := start + 1
		for end < len(runes) && measure(string(runes[start:end+1])) <= width {
			end++
		}
		frames = append(frames, string(runes[start:end]))
		if end == len(runes) {
			break
		}
	}
	return frames
}

func menuBarTitleFrameIndex(count int, elapsed time.Duration, playing bool) int {
	if count <= 1 || !playing {
		return 0
	}
	return int(menuBarScrollOffset(float64(count-1)*9, elapsed) / 9)
}

func menuBarControlIndex(x, itemWidth, imageWidth float64) int {
	if imageWidth <= 0 || imageWidth > itemWidth {
		return -1
	}
	x -= (itemWidth - imageWidth) / 2
	if x < 0 || x >= imageWidth {
		return -1
	}
	return int(x / (imageWidth / 4))
}

// A frame uses the real audio position, including pauses and seeks. The
// sweep frontier is fractional: it can move through a glyph, not just jump
// to the next character. Plain LRC uses the player's estimated timings.
func menuBarSmoothProgress(title string, lines []lyrics.Line, loaded bool, position time.Duration) (string, float64, time.Duration) {
	var timeline menuBarTimeline
	return timeline.progress(title, lines, loaded, position)
}

// The player's lyric slices are immutable after publication. Cache the
// normalized current line and its word-to-display mapping, not a second
// clock. Seeking or a new lyric slice selects a different cache key.
type menuBarTimeline struct {
	ready       bool
	line        *lyrics.Line
	next, end   time.Duration
	title, text string
	length      int
	wordLengths []int
	prefix      []int
	static      bool
}

func (t *menuBarTimeline) prepare(title string, line *lyrics.Line, next time.Duration) {
	*t = menuBarTimeline{ready: true, line: line, next: next, title: title, static: true}
	if line != nil {
		t.text = strings.Join(strings.Fields(line.Text), " ")
	}
	if t.text == "" {
		t.text = strings.TrimSpace(title)
		if t.text == "" {
			t.text = "Lilt Plus · 听我想听"
		}
		return
	}
	if lyrics.IsCredit(line.Text) || lyrics.IsInstrumental(line.Text) {
		return
	}
	t.static = false
	t.length = utf8.RuneCountInString(t.text)
	t.end = line.End
	if t.end <= line.At {
		t.end = next
	}
	var raw []rune
	for _, word := range line.Words {
		runes := []rune(word.Text)
		raw = append(raw, runes...)
		t.wordLengths = append(t.wordLengths, len(runes))
	}
	if len(raw) == 0 || strings.Join(strings.Fields(string(raw)), " ") != t.text {
		t.wordLengths = nil
		return
	}
	t.prefix = menuBarNormalizedPrefix(raw)
}

func (t *menuBarTimeline) progress(title string, lines []lyrics.Line, loaded bool, position time.Duration) (string, float64, time.Duration) {
	var line *lyrics.Line
	var next time.Duration
	if loaded {
		if i := lyrics.Index(lines, position); i >= 0 {
			line = &lines[i]
			next = line.End
			if i+1 < len(lines) {
				next = lines[i+1].At
			}
		} else if len(lines) > 0 {
			next = lines[0].At
		}
	}
	if !t.ready || line != t.line || next != t.next || title != t.title {
		t.prepare(title, line, next)
	}
	return t.progressAt(position)
}

// Evaluate the already selected line without changing its cache. Native
// animation plans are bounded by the next lyric boundary.
func (t *menuBarTimeline) progressAt(position time.Duration) (string, float64, time.Duration) {
	line := t.line
	elapsed := max(0, position)
	if line != nil {
		elapsed = max(0, position-line.At)
	}
	if t.static {
		return t.text, 0, elapsed
	}
	if len(t.prefix) > 0 {
		var sung float64
		for i, word := range line.Words {
			p := float64(word.Progress(position))
			sung += p * float64(t.wordLengths[i])
			if p < 1 {
				break
			}
		}
		return t.text, menuBarPrefixProgress(t.prefix, sung), elapsed
	}
	if t.end <= line.At {
		return t.text, 0, elapsed
	}
	return t.text, min(1.0, max(0.0, float64(elapsed)/float64(t.end-line.At))) * float64(t.length), elapsed
}

// Match strings.Fields normalization while keeping the fractional position.
// Internal runs of whitespace occupy a single character in the display.
func menuBarNormalizedProgress(raw []rune, sung float64) float64 {
	return menuBarPrefixProgress(menuBarNormalizedPrefix(raw), sung)
}

// Compute normalized rune boundaries once per line, not once per frame.
func menuBarNormalizedPrefix(raw []rune) []int {
	prefix := make([]int, len(raw)+1)
	last := len(raw) - 1
	for last >= 0 && unicode.IsSpace(raw[last]) {
		last--
	}
	seen, space := false, false
	for i, r := range raw {
		prefix[i+1] = prefix[i]
		if i > last {
			continue
		}
		if unicode.IsSpace(r) {
			if !seen || space {
				continue
			}
			space = true
		} else {
			seen, space = true, false
		}
		prefix[i+1]++
	}
	return prefix
}

func menuBarPrefixProgress(prefix []int, sung float64) float64 {
	if len(prefix) == 0 {
		return 0
	}
	sung = min(float64(len(prefix)-1), max(0, sung))
	i := int(sung)
	if i == len(prefix)-1 {
		return float64(prefix[i])
	}
	return float64(prefix[i]) + (sung-float64(i))*float64(prefix[i+1]-prefix[i])
}

// Prefix advances are measured in points with the actual font. Interpolate
// inside the current glyph's advance rather than treating all glyphs equally.
func menuBarSweepX(advances []float64, sung float64) float64 {
	if len(advances) < 2 {
		return 0
	}
	sung = min(float64(len(advances)-1), max(0.0, sung))
	i := int(sung)
	if i >= len(advances)-1 {
		return advances[len(advances)-1]
	}
	return advances[i] + (advances[i+1]-advances[i])*(sung-float64(i))
}

type menuBarAnimationFrame struct{ Offset, Sweep float64 }

// Quantize to half a logical point to avoid generating duplicate frames on
// Retina displays. The animation moves continuously through the viewport.
func menuBarAnimationGeometry(advances []float64, viewport, sung float64, elapsed time.Duration, plain bool) menuBarAnimationFrame {
	if len(advances) == 0 || viewport <= 0 {
		return menuBarAnimationFrame{}
	}
	width := advances[len(advances)-1]
	overflow := max(0.0, width-viewport)
	rawOffset := menuBarScrollOffset(overflow, elapsed)
	offset := min(overflow, math.Round(rawOffset*2)/2)
	if rawOffset >= overflow {
		offset = overflow
	}
	visible := min(viewport, width-offset)
	sweep := 0.0
	if !plain {
		frontier := menuBarSweepX(advances, sung) - offset
		sweep = min(visible, max(0.0, math.Round(frontier*2)/2))
		if frontier >= visible {
			sweep = visible
		}
	}
	return menuBarAnimationFrame{offset, sweep}
}
