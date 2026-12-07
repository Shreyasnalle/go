// Sample for this topic. The full notes and code are private.
package main

import (
	"errors"
	"fmt"
)

type Shape interface {
	Area() float64
}

type Square struct{ Side float64 }

func (s Square) Area() float64 { return s.Side * s.Side }

var ErrNotFound = errors.New("not found")

func find(id int) error {
	if id == 0 {
		return fmt.Errorf("looking up %d: %w", id, ErrNotFound)
	}
	return nil
}

func describe(v any) {
	switch val := v.(type) {
	case int:
		fmt.Println("an int:", val)
	case Shape:
		fmt.Println("a shape of area", val.Area())
	default:
		fmt.Println("something else")
	}
}

func main() {
	describe(Square{Side: 3})
	describe(7)

	err := find(0)
	fmt.Println("wrapped, still matches:", errors.Is(err, ErrNotFound))
}
