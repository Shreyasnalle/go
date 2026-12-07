// Sample for this topic. The full notes and code are private.
package main

import "fmt"

const limit = 3

// Two return values, both named.
func divide(a, b int) (quotient, remainder int) {
	quotient = a / b
	remainder = a % b
	return
}

func main() {
	var declared string = "var"
	short := "short form"
	fmt.Println(declared, short)

	q, r := divide(17, 5)
	fmt.Printf("17/5 = %d remainder %d\n", q, r)

	for i := 0; i < limit; i++ {
		fmt.Println("i =", i)
	}
}
