package batch

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestMapCancellationReturnsAndStopsCooperatingTasks(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan struct{}, 1)
	result := make(chan error, 1)
	go func() {
		_, err := Map(ctx, []int{1, 2, 3}, 1, func(ctx context.Context, _ int) (int, error) {
			started <- struct{}{}
			<-ctx.Done()
			return 0, ctx.Err()
		})
		result <- err
	}()
	waitSignal(t, started)
	cancel()
	if err := waitError(t, result); !errors.Is(err, context.Canceled) {
		t.Fatalf("error=%v, want context.Canceled", err)
	}
}

func waitError(t *testing.T, ch <-chan error) error {
	t.Helper()
	select {
	case err := <-ch:
		return err
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for cancellation")
		return nil
	}
}
