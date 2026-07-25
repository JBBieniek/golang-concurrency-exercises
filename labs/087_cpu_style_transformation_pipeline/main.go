package main

// Teaching notes:
// - Implementation lab: Lab 087: CPU-style transformation pipeline
// - Concepts: pipeline, stage ownership, channel close.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import "fmt"

func gen(nums ...int) <-chan int {
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	out := make(chan int)
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		// Defer the close so consumers using range can stop cleanly after this producer returns.
		defer close(out)
		// Range over a channel receives values until the channel is closed and drained.
		for _, n := range nums {
			out <- n
		}
	}()
	return out
}

func square(in <-chan int) <-chan int {
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	out := make(chan int)
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		// Defer the close so consumers using range can stop cleanly after this producer returns.
		defer close(out)
		// Range over a channel receives values until the channel is closed and drained.
		for n := range in {
			out <- n * n
		}
	}()
	return out
}

func even(in <-chan int) <-chan int {
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	out := make(chan int)
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		// Defer the close so consumers using range can stop cleanly after this producer returns.
		defer close(out)
		// Range over a channel receives values until the channel is closed and drained.
		for n := range in {
			if n%2 == 0 {
				out <- n
			}
		}
	}()
	return out
}

func main() {
	// Range over a channel receives values until the channel is closed and drained.
	for v := range even(square(gen(1, 2, 3, 4, 5))) {
		fmt.Println(v)
	}
}
