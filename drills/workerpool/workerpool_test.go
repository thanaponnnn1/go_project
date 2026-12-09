package workerpool

import (
	"context"
	"errors"
	"math/rand/v2"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

func sleepCtx(ctx context.Context, d time.Duration) error {
	select {
	case <-time.After(d):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func waitForGoroutines(t *testing.T, limit int) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for runtime.NumGoroutine() > limit {
		if time.Now().After(deadline) {
			t.Fatalf("goroutine leak: before=%d after=%d", limit, runtime.NumGoroutine())
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestEmptyInput(t *testing.T) {
	got, err := Process(context.Background(), 4, nil, func(ctx context.Context, n int) (int, error) {
		return n, nil
	})
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v; want empty result and nil error", got, err)
	}
}

func TestKeepsInputOrder(t *testing.T) {
	inputs := make([]int, 100)
	for i := range inputs {
		inputs[i] = i
	}

	got, err := Process(context.Background(), 8, inputs, func(ctx context.Context, n int) (int, error) {
		time.Sleep(time.Duration(rand.IntN(500)) * time.Microsecond)
		return n * n, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(inputs) {
		t.Fatalf("len = %d, want %d", len(got), len(inputs))
	}
	for i, v := range got {
		if v != i*i {
			t.Fatalf("results[%d] = %d, want %d", i, v, i*i)
		}
	}
}

func TestLimitsConcurrency(t *testing.T) {
	const workers = 4
	var running, peak atomic.Int32

	inputs := make([]int, 20)
	_, err := Process(context.Background(), workers, inputs, func(ctx context.Context, n int) (int, error) {
		now := running.Add(1)
		defer running.Add(-1)
		for {
			old := peak.Load()
			if now <= old || peak.CompareAndSwap(old, now) {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
		return n, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if p := peak.Load(); p > workers {
		t.Fatalf("peak concurrency = %d, must not exceed %d", p, workers)
	}
	if p := peak.Load(); p < 2 {
		t.Fatalf("peak concurrency = %d, jobs did not run in parallel", p)
	}
}

func TestStopsOnFirstError(t *testing.T) {
	before := runtime.NumGoroutine()
	errBoom := errors.New("boom")
	var calls atomic.Int32

	inputs := make([]int, 1000)
	for i := range inputs {
		inputs[i] = i
	}
	_, err := Process(context.Background(), 4, inputs, func(ctx context.Context, n int) (int, error) {
		calls.Add(1)
		if n == 5 {
			return 0, errBoom
		}
		return n, sleepCtx(ctx, 10*time.Millisecond)
	})

	if !errors.Is(err, errBoom) {
		t.Fatalf("err = %v, want errBoom", err)
	}
	if c := calls.Load(); c > 100 {
		t.Fatalf("fn was called %d times after the error; it should stop taking new work", c)
	}
	waitForGoroutines(t, before)
}

func TestStopsWhenCallerCancels(t *testing.T) {
	before := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)

	start := time.Now()
	_, err := Process(ctx, 4, make([]int, 100), func(ctx context.Context, n int) (int, error) {
		return n, sleepCtx(ctx, time.Second)
	})

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
		t.Fatalf("took %v after cancel; should return promptly", elapsed)
	}
	waitForGoroutines(t, before)
}
