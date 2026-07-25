package main

// Teaching notes:
// - Implementation lab: Lab 085: Prevent goroutine leak when consumer stops
// - Concepts: or-done pattern, cancellation, leak prevention.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import "fmt"

func orDone(done <-chan struct{}, in <-chan int) <-chan int {
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	out := make(chan int)
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		// Defer the close so consumers using range can stop cleanly after this producer returns.
		defer close(out)
		for {
			// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
			select {
			case <-done:
				return
			case v, ok := <-in:
				if !ok {
					return
				}
				// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
				select {
				case out <- v:
				case <-done:
					return
				}
			}
		}
	}()
	return out
}

func main() {
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	done := make(chan struct{})
	// Buffered channel: acts like a bounded queue. Sends block when full; receives block when empty.
	in := make(chan int, 5)
	for i := 0; i < 5; i++ {
		in <- i
	}
	// Closing signals that no more values will be sent. Usually only the sending/owner goroutine should close a channel.
	close(in)
	// Range over a channel receives values until the channel is closed and drained.
	for v := range orDone(done, in) {
		fmt.Println(v)
		if v == 2 {
			// Closing signals that no more values will be sent. Usually only the sending/owner goroutine should close a channel.
			close(done)
		}
	}
}
