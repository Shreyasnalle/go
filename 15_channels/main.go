// Sample for this topic. The full notes and code are private.
package main

import (
	"fmt"
	"time"
)

// Directional types: jobs can only be read, results only written.
func worker(jobs <-chan int, results chan<- int) {
	for j := range jobs {
		results <- j * 2
	}
}

func main() {
	jobs := make(chan int, 5)
	results := make(chan int, 5)

	for w := 0; w < 3; w++ {
		go worker(jobs, results)
	}
	for j := 1; j <= 5; j++ {
		jobs <- j
	}
	close(jobs)

	for i := 0; i < 5; i++ {
		fmt.Println("result:", <-results)
	}

	done := make(chan bool)
	go func() {
		time.Sleep(10 * time.Millisecond)
		done <- true
	}()

	select {
	case <-done:
		fmt.Println("finished")
	case <-time.After(time.Second):
		fmt.Println("timed out")
	}
}
