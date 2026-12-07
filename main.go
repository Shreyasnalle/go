// A generic starter file. The notes and code for each topic are private.
package main

import "fmt"

func main() {
	topics := []string{
		"introduction", "basics", "flow control", "defer", "pointers",
		"structs", "arrays", "slices", "maps", "function values and closures",
		"methods", "interfaces", "generics", "goroutines", "channels",
	}

	for i, topic := range topics {
		fmt.Printf("%02d  %s\n", i+1, topic)
	}
}
