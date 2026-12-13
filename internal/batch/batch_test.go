package batch

import (
	"context"
	"errors"
	"reflect"
	"sync/atomic"
	"testing"
	"time"
)

func TestMapPreservesOrderAndLimitsWorkers(t *testing.T) {
	inputs := []int{1, 2, 3, 4, 5}
	const limit = 2
	started := make(chan struct{}, len(inputs))
	release := make(chan struct{}, len(inputs))
	var active, peak atomic.Int32
	result := make(chan struct {
		values []int
		err    error
	}, 1)
	go func() {
		values, err := Map(context.Background(), inputs, limit, func(_ context.Context, value int) (int, error) {
			current := active.Add(1)
			defer active.Add(-1)
			for old := peak.Load(); current > old && !peak.CompareAndSwap(old, current); old = peak.Load() {
			}
			started <- struct{}{}
			<-release
			return value * value, nil
		})
		result <- struct {
			values []int
			err    error
		}{values, err}
	}()

	for range limit {
		waitSignal(t, started)
	}
	if got := peak.Load(); got > limit {
		t.Fatalf("peak active=%d, limit=%d", got, limit)
	}
	for range len(inputs) {
		release <- struct{}{}
	}
	got := waitResult(t, result)
	if got.err != nil {
		t.Fatal(got.err)
	}
	if want := []int{1, 4, 9, 16, 25}; !reflect.DeepEqual(got.values, want) {
		t.Fatalf("results=%v, want %v", got.values, want)
	}
	if got := peak.Load(); got > limit {
		t.Fatalf("peak active=%d, limit=%d", got, limit)
	}
}

func TestMapReturnsTaskError(t *testing.T) {
	wantErr := errors.New("task failed")
	got, err := Map(context.Background(), []int{1, 2}, 1, func(_ context.Context, _ int) (int, error) {
		return 0, wantErr
	})
	if !errors.Is(err, wantErr) || got != nil {
		t.Fatalf("Map()=(%v,%v), want (nil, task error)", got, err)
	}
}

func TestMapValidatesArgumentsAndEmptyInput(t *testing.T) {
	for _, limit := range []int{0, -1} {
		if _, err := Map(context.Background(), []int{1}, limit, func(_ context.Context, n int) (int, error) { return n, nil }); !errors.Is(err, ErrInvalidLimit) {
			t.Errorf("limit %d: error=%v", limit, err)
		}
	}
	calls := 0
	values, err := Map(context.Background(), []int{}, 1, func(_ context.Context, n int) (int, error) {
		calls++
		return n, nil
	})
	if err != nil || values == nil || len(values) != 0 || calls != 0 {
		t.Fatalf("empty Map()=(%v,%v), calls=%d", values, err, calls)
	}
}

func waitSignal(t *testing.T, ch <-chan struct{}) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for task event")
	}
}

func waitResult(t *testing.T, ch <-chan struct {
	values []int
	err    error
}) struct {
	values []int
	err    error
} {
	t.Helper()
	select {
	case result := <-ch:
		return result
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for Map result")
		return struct {
			values []int
			err    error
		}{}
	}
}
