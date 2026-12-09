package ratelimit

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{t: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

func countAllowed(l *Limiter, attempts int) int {
	n := 0
	for range attempts {
		if l.Allow() {
			n++
		}
	}
	return n
}

func TestStartsFull(t *testing.T) {
	l := New(1, 5, newFakeClock().Now)
	if got := countAllowed(l, 10); got != 5 {
		t.Fatalf("allowed %d of 10 at start, want 5 (the burst)", got)
	}
}

func TestRefillsOverTime(t *testing.T) {
	clock := newFakeClock()
	l := New(2, 5, clock.Now)
	countAllowed(l, 5)

	clock.Advance(500 * time.Millisecond)
	if got := countAllowed(l, 10); got != 1 {
		t.Fatalf("after 500ms at 2/s: allowed %d, want 1", got)
	}
}

func TestNeverExceedsBurst(t *testing.T) {
	clock := newFakeClock()
	l := New(2, 5, clock.Now)
	countAllowed(l, 5)

	clock.Advance(time.Hour)
	if got := countAllowed(l, 100); got != 5 {
		t.Fatalf("after a long idle: allowed %d, want 5 (bucket must cap at burst)", got)
	}
}

func TestFractionalRefill(t *testing.T) {
	clock := newFakeClock()
	l := New(1, 1, clock.Now)
	countAllowed(l, 1)

	clock.Advance(999 * time.Millisecond)
	if l.Allow() {
		t.Fatal("allowed after 999ms at 1/s; less than one token has refilled")
	}
	clock.Advance(2 * time.Millisecond)
	if !l.Allow() {
		t.Fatal("denied after 1001ms at 1/s; one full token has refilled")
	}
}

func TestConcurrentCallersShareOneBucket(t *testing.T) {
	l := New(1, 50, newFakeClock().Now)

	var allowed atomic.Int32
	var wg sync.WaitGroup
	for range 200 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if l.Allow() {
				allowed.Add(1)
			}
		}()
	}
	wg.Wait()

	if got := allowed.Load(); got != 50 {
		t.Fatalf("200 concurrent callers: allowed %d, want exactly 50", got)
	}
}
