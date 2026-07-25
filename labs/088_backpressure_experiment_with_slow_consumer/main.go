package main

// Teaching notes:
// - Implementation lab: Lab 088: Backpressure experiment with slow consumer
// - Concepts: buffered channel, backpressure, producer-consumer.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"time"
)

func main() {
	// Buffered channel: acts like a bounded queue. Sends block when full; receives block when empty.
	ch := make(chan int, 2)
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		for i := 1; i <= 5; i++ {
			fmt.Println("sending", i)
			ch <- i
			fmt.Println("sent", i)
		}
		// Closing signals that no more values will be sent. Usually only the sending/owner goroutine should close a channel.
		close(ch)
	}()

	// Range over a channel receives values until the channel is closed and drained.
	for v := range ch {
		time.Sleep(80 * time.Millisecond)
		fmt.Println("received", v)
	}
}
