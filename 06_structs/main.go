// Sample for this topic. The full notes and code are private.
package main

import (
	"encoding/json"
	"fmt"
)

type Address struct {
	City string `json:"city"`
}

type User struct {
	Name    string  `json:"name"`
	Age     int     `json:"age"`
	Address Address `json:"address"`
}

func main() {
	u := User{Name: "Ada", Age: 36, Address: Address{City: "London"}}

	p := &u
	p.Age++ // Go follows the pointer for you

	out, _ := json.Marshal(u)
	fmt.Println(string(out))

	// Structs are comparable when all their fields are.
	fmt.Println("equal:", u == User{Name: "Ada", Age: 37, Address: Address{City: "London"}})
}
