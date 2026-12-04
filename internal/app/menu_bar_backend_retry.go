package app

import "time"

// Runtime-only state. A temporary failure is not a user preference.
// The existing lyric refresh clock checks this deadline; never start a timer
// or spin retrying an unsupported AppKit layer.
type menuBarBackendRetry struct {
	next  time.Time
	delay time.Duration
}

func (r *menuBarBackendRetry) ready(now time.Time) bool {
	return !now.Before(r.next)
}

// fail returns true only on the first failure in a sequence, for logging.
func (r *menuBarBackendRetry) fail(now time.Time) bool {
	first := r.delay == 0
	if first {
		r.delay = 250 * time.Millisecond
	} else {
		r.delay = min(30*time.Second, r.delay*2)
	}
	r.next = now.Add(r.delay)
	return first
}

func (r *menuBarBackendRetry) reset() { *r = menuBarBackendRetry{} }
