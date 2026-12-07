// Sample for this topic. The full notes and code are private.
package main

import "fmt"

// A function type, so functions can be passed around like any value.
type transform func(int) int

func apply(nums []int, f transform) []int {
	out := make([]int, 0, len(nums))
	for _, n := range nums {
		out = append(out, f(n))
	}
	return out
}

// counter closes over count, which survives between calls.
func counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

func main() {
	square := func(n int) int { return n * n }
	fmt.Println(apply([]int{1, 2, 3}, square))

	next := counter()
	fmt.Println(next(), next(), next())
}
