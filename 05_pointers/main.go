// Sample for this topic. The full notes and code are private.
package main

import "fmt"

func double(n *int) {
	*n *= 2
}

func main() {
	n := 21
	double(&n)
	fmt.Println("doubled in place:", n)

	var p *int
	fmt.Println("zero value of a pointer is nil:", p == nil)

	q := new(int)
	*q = 5
	fmt.Println("new(int) gives a pointer to zero, set to:", *q)
}
