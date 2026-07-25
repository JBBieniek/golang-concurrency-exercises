package main

// Teaching notes:
// - Implementation lab: Lab 008: Disable select cases with nil channels
// - Concepts: select, nil channels, state machines.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import "fmt"

func main() {
	// Buffered channel: acts like a bounded queue. Sends block when full; receives block when empty.
	a := make(chan int, 1)
	// Buffered channel: acts like a bounded queue. Sends block when full; receives block when empty.
	b := make(chan int, 1)
	a <- 10
	b <- 20
	// Closing signals that no more values will be sent. Usually only the sending/owner goroutine should close a channel.
	close(a)
	// Closing signals that no more values will be sent. Usually only the sending/owner goroutine should close a channel.
	close(b)

	for a != nil || b != nil {
		// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
		select {
		case v, ok := <-a:
			if !ok {
				a = nil
				continue
			}
			fmt.Println("a", v)
		case v, ok := <-b:
			if !ok {
				b = nil
				continue
			}
			fmt.Println("b", v)
		}
	}
}
