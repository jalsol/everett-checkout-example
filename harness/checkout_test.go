package harness_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/jalsol/everett-checkout-example"
	"github.com/jalsol/everett/scenario"
)

func TestCheckout(t *testing.T) {
	cart := checkout.NewCart(100)

	scenario.RunTest(t, scenario.TestPlan{
		Actions: []scenario.TestAction{
			{Name: "apply-discount", Run: func(context.Context) error {
				cart.ApplyDiscount(10)
				return nil
			}},
			{Name: "checkout", Run: func(context.Context) error {
				cart.Checkout()
				return nil
			}},
		},
		Check: func(context.Context) error {
			if cart.Charged() != cart.Total() {
				return fmt.Errorf("charged %d, expected %d", cart.Charged(), cart.Total())
			}
			return nil
		},
	})
}
