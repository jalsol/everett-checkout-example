package harness_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	checkout "github.com/jalsol/everett-checkout-example"
	"github.com/jalsol/everett/scenario"
)

// TestCartRequests fuzzes a single-threaded request sequence. The workload owns
// every call and the branch order; Everett only supplies its inputs.
func TestCartRequests(t *testing.T) {
	scenario.RunWorkload(t, scenario.Workload{
		Properties: []scenario.Property{{ID: "cart-charge", Kind: scenario.Always}},
		Run: func(_ context.Context, ctx *scenario.WorkloadContext) error {
			cart := checkout.NewCart(100)
			cart.Checkout()
			steps := ctx.Int(1, 4)
			for range steps {
				switch ctx.Int(1, 4) {
				case 1:
					cart.Checkout()
				case 2:
					cart.ApplyDiscount(10)
				case 3:
					cart.ApplyDiscount(20)
				case 4:
					cart.ApplyDiscount(30)
				}
			}
			ctx.Always("cart-charge", cart.Charged() == cart.Total(),
				fmt.Sprintf("charged %d, total %d", cart.Charged(), cart.Total()))
			return nil
		},
	})
}

// TestCartConcurrent lets the product's own goroutine run while the workload
// updates the cart. The simulated scheduler decides whether the async snapshot
// sees the discount.
func TestCartConcurrent(t *testing.T) {
	scenario.RunWorkload(t, scenario.Workload{
		Properties: []scenario.Property{{ID: "async-cart-saved", Kind: scenario.Always}},
		Run: func(_ context.Context, ctx *scenario.WorkloadContext) error {
			cart := checkout.NewCart(100)
			delay := time.Duration(2-ctx.Int(1, 2)) * time.Millisecond
			cart.CheckoutAsync(delay)
			cart.ApplyDiscount(ctx.Int(1, 2))
			cart.Wait()
			ctx.Always("async-cart-saved", cart.Saved() == cart.Total(),
				fmt.Sprintf("saved %d, total %d", cart.Saved(), cart.Total()))
			return nil
		},
	})
}
