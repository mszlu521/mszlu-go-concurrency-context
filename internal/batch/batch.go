package batch

import (
	"context"
	"errors"
	"sync"
)

var ErrInvalidLimit = errors.New("worker limit must be positive")

// Map applies fn with at most limit workers and returns results in input order.
// A task error cancels sibling work; fn must cooperate with context cancellation.
func Map[T any, R any](ctx context.Context, inputs []T, limit int, fn func(context.Context, T) (R, error)) ([]R, error) {
	if ctx == nil {
		return nil, errors.New("context must not be nil")
	}
	if limit < 1 {
		return nil, ErrInvalidLimit
	}
	if fn == nil {
		return nil, errors.New("task function must not be nil")
	}
	if len(inputs) == 0 {
		return []R{}, nil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	workCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	results := make([]R, len(inputs))
	jobs := make(chan int)
	producerDone := make(chan struct{})
	var workers sync.WaitGroup
	var firstErr error
	var errorOnce sync.Once

	workerCount := min(limit, len(inputs))
	workers.Add(workerCount)
	for range workerCount {
		go func() {
			defer workers.Done()
			for {
				select {
				case <-workCtx.Done():
					return
				case index, ok := <-jobs:
					if !ok {
						return
					}
					value, err := fn(workCtx, inputs[index])
					if err != nil {
						errorOnce.Do(func() {
							firstErr = err
							cancel()
						})
						return
					}
					results[index] = value
				}
			}
		}()
	}

	go func() {
		defer close(producerDone)
		defer close(jobs)
		for index := range inputs {
			select {
			case <-workCtx.Done():
				return
			case jobs <- index:
			}
		}
	}()

	workers.Wait()
	<-producerDone
	if firstErr != nil {
		return nil, firstErr
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return results, nil
}
