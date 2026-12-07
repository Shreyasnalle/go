// Sample for this topic. The full notes and code are private.
package main

import "fmt"

func classify(n int) string {
	switch {
	case n < 0:
		return "negative"
	case n == 0:
		return "zero"
	default:
		return "positive"
	}
}

func main() {
	// The short statement scopes n to the if.
	if n := 42; n > 10 {
		fmt.Println(n, "is over ten")
	}

	for _, n := range []int{-1, 0, 7} {
		fmt.Println(n, "is", classify(n))
	}

	switch day := "sat"; day {
	case "sat", "sun":
		fmt.Println("weekend")
	default:
		fmt.Println("weekday")
	}
}
