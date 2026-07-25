package main

// Teaching notes:
// - Implementation lab: Lab 076: Channel-owned aggregation map
// - Concepts: metrics, single writer, aggregation.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import "fmt"

type Metric struct {
	Name  string
	Value int
}

func main() {
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	in := make(chan Metric)
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	done := make(chan map[string]int)
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		totals := map[string]int{}
		// Range over a channel receives values until the channel is closed and drained.
		for m := range in {
			totals[m.Name] += m.Value
		}
		done <- totals
	}()
	in <- Metric{"gpu_ok", 1}
	in <- Metric{"gpu_ok", 1}
	in <- Metric{"gpu_bad", 1}
	// Closing signals that no more values will be sent. Usually only the sending/owner goroutine should close a channel.
	close(in)
	fmt.Println(<-done)
}
