// Sample for this topic. The full notes and code are private.
package main

import "fmt"

func main() {
	s := make([]int, 0, 2)
	for i := 1; i <= 5; i++ {
		s = append(s, i)
		fmt.Printf("len %d cap %d\n", len(s), cap(s))
	}

	fmt.Println("a slice of the slice:", s[1:3])

	var empty []int
	fmt.Println("nil slice:", empty == nil, "len", len(empty))

	dst := make([]int, len(s))
	copy(dst, s)
	fmt.Println("copied:", dst)
}
