package flagship_test

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"example.org/semaphore-repro/upstream"
	"github.com/jalsol/everett/scenario"
)

const (
	safetyWait    = 50 * time.Millisecond
	requestCount  = 3
	maxDecision   = 100
	maxDeadlineMS = 10
	maxHoldMS     = 5
)

type request struct {
	weight      int64
	hold        time.Duration
	hasDeadline bool
	deadline    time.Duration
}

type result struct {
	request
	err error
}

func TestWeightedWorkload(t *testing.T) {
	scenario.RunWorkload(t, scenario.Workload{
		Properties: []scenario.Property{{ID: "request-progress", Kind: scenario.Always}},
		Run: func(ctx context.Context, w *scenario.WorkloadContext) error {
			// Every decision has the same kind and range, so a mutated tape
			// stays valid when its length changes.
			next := func() int { return w.Int(1, maxDecision) }
			capacity := int64(15 + (next()-1)%10)
			held := int64(1 + (next()-1)%2)
			free := capacity - held

			requests := make([]request, 0, requestCount)
			for range requestCount {
				r := request{
					weight:   1 + int64((next()-1)%int(capacity)),
					hold:     time.Duration((next()-1)%maxHoldMS) * time.Millisecond,
					deadline: time.Duration(1+(next()-1)%maxDeadlineMS) * time.Millisecond,
				}
				// A request that cannot fit backs off quickly; the others wait.
				r.hasDeadline = r.weight > free
				requests = append(requests, r)
			}

			base := time.Now()
			safety := base.Add(safetyWait)
			sem := semaphore.NewWeighted(capacity)
			if err := sem.Acquire(ctx, held); err != nil {
				return err
			}
			defer sem.Release(held)

			results := make([]result, len(requests))
			var wg sync.WaitGroup
			for i, r := range requests {
				wg.Add(1)
				go func() {
					defer wg.Done()
					var rctx context.Context
					var cancel context.CancelFunc
					if r.hasDeadline {
						rctx, cancel = context.WithTimeout(ctx, r.deadline)
					} else {
						rctx, cancel = context.WithDeadline(ctx, safety)
					}
					defer cancel()
					err := sem.Acquire(rctx, r.weight)
					if err == nil {
						if r.hold > 0 {
							time.Sleep(r.hold)
						}
						sem.Release(r.weight)
					}
					results[i] = result{request: r, err: err}
				}()
			}
			wg.Wait()

			for i, r := range results {
				ok := r.weight > free || r.err == nil
				detail := fmt.Sprintf("request %d weight=%d deadline=%s acquire=%v; capacity=%d held=%d free=%d",
					i, r.weight, describeDeadline(r.request), r.err, capacity, held, free)
				w.Always("request-progress", ok, detail)
			}
			return nil
		},
	})
}

func describeDeadline(r request) string {
	if !r.hasDeadline {
		return safetyWait.String() + " safety"
	}
	return r.deadline.String()
}
