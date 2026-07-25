package main

// Teaching notes:
// - Implementation lab: Lab 082: Try-send / try-receive style select
// - Concepts: select, default, non-blocking poll.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import "fmt"

func main() {
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	ch := make(chan int)
	// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
	select {
	case v := <-ch:
		fmt.Println("received", v)
	default:
		fmt.Println("nothing ready; avoid blocking")
	}
}
