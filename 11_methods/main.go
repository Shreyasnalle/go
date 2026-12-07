// Sample for this topic. The full notes and code are private.
package main

import "fmt"

type Counter struct {
	n int
}

// Pointer receiver: the change sticks.
func (c *Counter) Inc() { c.n++ }

// Value receiver: works on a copy.
func (c Counter) Value() int { return c.n }

// Methods work on named types that are not structs too.
type Celsius float64

func (c Celsius) String() string {
	return fmt.Sprintf("%.1f°C", float64(c))
}

func main() {
	var c Counter
	c.Inc() // Go takes &c for you
	c.Inc()
	fmt.Println("count:", c.Value())

	fmt.Println(Celsius(21.5))
}
