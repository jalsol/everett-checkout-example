package checkout

import "testing"

func TestCheckoutUsesCurrentTotal(t *testing.T) {
	cart := NewCart(100)
	cart.ApplyDiscount(10)
	cart.Checkout()

	if got := cart.Charged(); got != 90 {
		t.Fatalf("charged %d, want 90", got)
	}
}
