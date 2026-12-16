package checkout

import (
	"sync"
	"time"
)

// Cart tracks the current total and the amount recorded at checkout. CheckoutAsync
// records it from an application-owned goroutine.
type Cart struct {
	mu      sync.Mutex
	total   int
	charged int
	saved   int
	saving  sync.WaitGroup
}

func NewCart(total int) *Cart {
	return &Cart{total: total}
}

func (c *Cart) ApplyDiscount(amount int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.total -= amount
}

func (c *Cart) Checkout() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.charged = c.total
}

func (c *Cart) CheckoutAsync(delay time.Duration) {
	c.saving.Add(1)
	go func() {
		defer c.saving.Done()
		if delay > 0 {
			time.Sleep(delay)
		}
		c.mu.Lock()
		total := c.total
		c.mu.Unlock()
		c.mu.Lock()
		c.saved = total
		c.mu.Unlock()
	}()
}

func (c *Cart) Wait() {
	c.saving.Wait()
}

func (c *Cart) Total() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.total
}

func (c *Cart) Charged() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.charged
}

func (c *Cart) Saved() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.saved
}
