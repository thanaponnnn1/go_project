package ttlcache

import (
	"strconv"
	"sync"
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

func TestGetReturnsWhatWasSet(t *testing.T) {
	c := New[string, int](time.Minute, newFakeClock().Now)
	c.Set("a", 1)

	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Fatalf("Get(a) = %v, %v; want 1, true", v, ok)
	}
	if v, ok := c.Get("missing"); ok || v != 0 {
		t.Fatalf("Get(missing) = %v, %v; want 0, false", v, ok)
	}
}

func TestExpiresExactlyAtTTL(t *testing.T) {
	clock := newFakeClock()
	c := New[string, int](time.Minute, clock.Now)
	c.Set("a", 1)

	clock.Advance(time.Minute - time.Nanosecond)
	if _, ok := c.Get("a"); !ok {
		t.Fatal("expired 1ns before its TTL")
	}
	clock.Advance(time.Nanosecond)
	if v, ok := c.Get("a"); ok || v != 0 {
		t.Fatalf("Get at TTL = %v, %v; want 0, false", v, ok)
	}
}

func TestSetAgainRestartsTTL(t *testing.T) {
	clock := newFakeClock()
	c := New[string, int](time.Minute, clock.Now)
	c.Set("a", 1)

	clock.Advance(50 * time.Second)
	c.Set("a", 2)
	clock.Advance(50 * time.Second)

	if v, ok := c.Get("a"); !ok || v != 2 {
		t.Fatalf("Get(a) = %v, %v; want 2, true (second Set restarts the TTL)", v, ok)
	}
}

func TestDelete(t *testing.T) {
	c := New[string, int](time.Minute, newFakeClock().Now)
	c.Set("a", 1)
	c.Delete("a")
	c.Delete("never-set")

	if _, ok := c.Get("a"); ok {
		t.Fatal("Get(a) found a deleted key")
	}
}

func TestLenCountsOnlyLiveEntries(t *testing.T) {
	clock := newFakeClock()
	c := New[string, int](time.Minute, clock.Now)
	c.Set("old", 1)
	clock.Advance(30 * time.Second)
	c.Set("new", 2)
	clock.Advance(30 * time.Second)

	if got := c.Len(); got != 1 {
		t.Fatalf("Len = %d, want 1 (\"old\" has expired)", got)
	}
}

func TestConcurrentAccess(t *testing.T) {
	c := New[string, int](time.Minute, newFakeClock().Now)

	var wg sync.WaitGroup
	for g := range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 200 {
				key := strconv.Itoa(i % 20)
				c.Set(key, g)
				c.Get(key)
				if i%10 == 0 {
					c.Delete(key)
				}
				c.Len()
			}
		}()
	}
	wg.Wait()
}

func BenchmarkGet(b *testing.B) {
	c := New[string, int](time.Minute, time.Now)
	keys := make([]string, 1000)
	for i := range keys {
		keys[i] = strconv.Itoa(i)
		c.Set(keys[i], i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		c.Get(keys[i%len(keys)])
	}
}

func BenchmarkSet(b *testing.B) {
	c := New[string, int](time.Minute, time.Now)
	keys := make([]string, 1000)
	for i := range keys {
		keys[i] = strconv.Itoa(i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		c.Set(keys[i%len(keys)], i)
	}
}

func BenchmarkGetParallel(b *testing.B) {
	c := New[string, int](time.Minute, time.Now)
	keys := make([]string, 1000)
	for i := range keys {
		keys[i] = strconv.Itoa(i)
		c.Set(keys[i], i)
	}
	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			c.Get(keys[i%len(keys)])
			i++
		}
	})
}
