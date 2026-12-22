package worker

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"
)

const maxRetryBackoff time.Duration = 30 * time.Second

type Worker struct {
	name string
	fn   func(context.Context) error
}

func NewWorker(name string, fn func(context.Context) error) *Worker {
	return &Worker{name: name, fn: fn}
}

func (w *Worker) Run(ctx context.Context, wg *sync.WaitGroup) {
	wg.Add(1)

	go func(ctx context.Context, fn func(context.Context) error, name string) {
		defer wg.Done()

		backoff := time.Second

		for {
			err := fn(ctx)
			if err != nil && (errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)) {
				log.Printf("[INFO]: worker stopped (worker=%s)", name)
				return
			}
			if err == nil {
				err = errors.New("worker exited unexpectedly")
			}

			log.Printf("[ERROR]: worker failed (worker=%s): %v. Retrying in %s", name, err, backoff)

			select {
			case <-ctx.Done():
				log.Printf("[INFO]: worker stopped (worker=%s)", name)
				return
			case <-time.After(backoff):
				if backoff < maxRetryBackoff {
					backoff *= 2
				} else {
					backoff = maxRetryBackoff
				}
			}
		}
	}(ctx, w.fn, w.name)
}
