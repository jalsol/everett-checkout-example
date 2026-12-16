//go:build sim

package flagship

import (
	"math/rand/v2"
	"testing"
)

// TestWeightedRandom is the control that takes the same workload inputs from
// the simulator's random stream instead of Everett's decision tape.
func TestWeightedRandom(t *testing.T) {
	capacity, held, results, err := runWeighted(t.Context(), func() int {
		return 1 + rand.IntN(maxDecision)
	})
	if err != nil {
		t.Fatal(err)
	}
	for i, r := range results {
		if !progress(r, capacity-held) {
			t.Error(describeResult(i, r, capacity, held))
		}
	}
}
