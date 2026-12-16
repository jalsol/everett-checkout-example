package repro_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"example.org/semaphore-repro/upstream"
	"github.com/jalsol/everett/scenario"
)

func TestCancellation(t *testing.T) {
	scenario.RunWorkload(t, scenario.Workload{
		Properties: []scenario.Property{{ID: "small-request-progress", Kind: scenario.Always}},
		Run: func(ctx context.Context, w *scenario.WorkloadContext) error {
			s := semaphore.NewWeighted(10)
			if err := s.Acquire(ctx, 1); err != nil {
				return err
			}
			defer s.Release(1)
			large, cancel := context.WithCancel(ctx)
			defer cancel()
			done := make(chan error, 1)
			go func() { done <- s.Acquire(large, 10) }()
			time.Sleep(time.Millisecond)
			small, stop := context.WithCancel(ctx)
			defer stop()
			go func() { time.Sleep(10 * time.Millisecond); stop() }()
			go cancel()
			err := s.Acquire(small, 1)
			if err == nil {
				s.Release(1)
			}
			if cause := <-done; cause != context.Canceled {
				return fmt.Errorf("large request: %v", cause)
			}
			w.Always("small-request-progress", err == nil, fmt.Sprintf("large request canceled, 9 units available, acquire(1) returned %v", err))
			return nil
		},
	})
}
