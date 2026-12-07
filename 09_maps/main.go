// Sample for this topic. The full notes and code are private.
package main

import "fmt"

func main() {
	counts := make(map[string]int)
	for _, word := range []string{"go", "is", "go"} {
		counts[word]++
	}

	// The comma ok idiom tells a missing key from a zero value.
	if n, ok := counts["go"]; ok {
		fmt.Println("go appears", n, "times")
	}

	delete(counts, "is")
	fmt.Println("after delete:", counts)

	// Iteration order is deliberately random.
	for word, n := range counts {
		fmt.Println(word, n)
	}
}
