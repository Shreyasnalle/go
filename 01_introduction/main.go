// Sample for this topic. The full notes and code are private.
package main

import "fmt"

// Exported names start with a capital letter; unexported ones do not.
const Greeting = "hello"

func main() {
	fmt.Println(Greeting, "from Go")
}
