package main

// Teaching notes:
// - Implementation lab: Lab 005: Channel ownership and close discipline
// - Concepts: channel ownership, close, range.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import "fmt"

func produce(out chan<- int) {
	// Defer the close so consumers using range can stop cleanly after this producer returns.
	defer close(out)
	for i := 1; i <= 3; i++ {
		out <- i
	}
}

func main() {
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	ch := make(chan int)
	// Start work concurrently in a new goroutine. The caller continues immediately.
	go produce(ch)
	// Range over a channel receives values until the channel is closed and drained.
	for v := range ch {
		fmt.Println("value", v)
	}
	fmt.Println("producer closed channel")
}
