package app

import (
	"testing"
	"time"
)

func TestMenuBarBackendRetry(t *testing.T) {
	now := time.Unix(100, 0)
	var r menuBarBackendRetry
	if !r.ready(now) || !r.fail(now) {
		t.Fatal("first attempt and failure")
	}
	if r.ready(now) || r.ready(now.Add(249*time.Millisecond)) || !r.ready(now.Add(250*time.Millisecond)) {
		t.Fatal("first retry deadline")
	}
	for _, want := range []time.Duration{500 * time.Millisecond, time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second, 30 * time.Second, 30 * time.Second} {
		now = r.next
		if !r.ready(now) || r.fail(now) || r.next.Sub(now) != want {
			t.Fatalf("backoff: %v want %v", r.delay, want)
		}
	}
	r.reset()
	if !r.ready(now) || !r.fail(now) || r.delay != 250*time.Millisecond {
		t.Fatal("reset")
	}
}

func TestMenuBarBackendRetryIndependent(t *testing.T) {
	now := time.Unix(100, 0)
	var layer, system menuBarBackendRetry
	system.fail(now)
	if !layer.ready(now) || system.ready(now) {
		t.Fatal("system failure must permit manual layers")
	}
	layer.fail(now)
	system.reset()
	if layer.ready(now) || !system.ready(now) {
		t.Fatal("independent state")
	}
}
