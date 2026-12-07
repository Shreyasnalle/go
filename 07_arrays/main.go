// Sample for this topic. The full notes and code are private.
package main

import "fmt"

func main() {
	primes := [...]int{2, 3, 5, 7}
	fmt.Println(primes, "has length", len(primes))

	// Arrays are copied on assignment, not shared.
	clone := primes
	clone[0] = 0
	fmt.Println("original:", primes, "clone:", clone)

	var grid [2][3]int
	grid[1][2] = 9
	fmt.Println("2D:", grid)
}
