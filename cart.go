package checkout

// Cart tracks the current total and the amount recorded at checkout.
type Cart struct {
	total   int
	charged int
}

func NewCart(total int) *Cart {
	return &Cart{total: total}
}

func (c *Cart) ApplyDiscount(amount int) {
	c.total -= amount
}

func (c *Cart) Checkout() {
	c.charged = c.total
}

func (c *Cart) Total() int {
	return c.total
}

func (c *Cart) Charged() int {
	return c.charged
}
