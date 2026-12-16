package flagship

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
			capacity, held, results, err := runWeighted(ctx, func() int { return w.Int(1, maxDecision) })
			if err != nil {
				return err
			}
			for i, r := range results {
				w.Always("request-progress", progress(r, capacity-held), describeResult(i, r, capacity, held))
			}
			return nil
		},
	})
}

func runWeighted(ctx context.Context, next func() int) (int64, int64, []result, error) {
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
		return 0, 0, nil, err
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
	return capacity, held, results, nil
}

// progress is false when a request that fits the unheld capacity times out.
func progress(r result, free int64) bool {
	return r.weight > free || r.err == nil
}

func describeResult(i int, r result, capacity, held int64) string {
	return fmt.Sprintf("request %d weight=%d deadline=%s acquire=%v; capacity=%d held=%d free=%d",
		i, r.weight, describeDeadline(r.request), r.err, capacity, held, capacity-held)
}

func describeDeadline(r request) string {
	if !r.hasDeadline {
		return safetyWait.String() + " safety"
	}
	return r.deadline.String()
}
