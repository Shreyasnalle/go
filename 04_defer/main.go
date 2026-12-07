// Sample for this topic. The full notes and code are private.
package main

import "fmt"

func main() {
	defer fmt.Println("runs third")
	defer fmt.Println("runs second")
	fmt.Println("runs first")

	// Arguments are evaluated when the call is deferred, not when it runs.
	n := 1
	defer fmt.Println("n was", n)
	n = 99

	safe()
}

func safe() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("recovered from:", r)
		}
	}()
	panic("something broke")
}
