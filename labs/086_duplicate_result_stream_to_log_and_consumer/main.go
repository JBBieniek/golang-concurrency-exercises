package main

// Teaching notes:
// - Implementation lab: Lab 086: Duplicate result stream to log and consumer
// - Concepts: tee pattern, duplicating streams, select.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import "fmt"

func tee(in <-chan int) (<-chan int, <-chan int) {
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	a := make(chan int)
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	b := make(chan int)
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		// Defer the close so consumers using range can stop cleanly after this producer returns.
		defer close(a)
		// Defer the close so consumers using range can stop cleanly after this producer returns.
		defer close(b)
		// Range over a channel receives values until the channel is closed and drained.
		for v := range in {
			a, b := a, b
			for i := 0; i < 2; i++ {
				// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
				select {
				case a <- v:
					a = nil
				case b <- v:
					b = nil
				}
			}
		}
	}()
	return a, b
}

func main() {
	// Buffered channel: acts like a bounded queue. Sends block when full; receives block when empty.
	in := make(chan int, 3)
	in <- 1
	in <- 2
	in <- 3
	// Closing signals that no more values will be sent. Usually only the sending/owner goroutine should close a channel.
	close(in)
	a, b := tee(in)
	fmt.Println(<-a, <-b)
	fmt.Println(<-a, <-b)
	fmt.Println(<-a, <-b)
}
