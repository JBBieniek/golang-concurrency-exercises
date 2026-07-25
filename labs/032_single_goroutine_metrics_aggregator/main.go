package main

// Teaching notes:
// - Implementation lab: Lab 032: Single-goroutine metrics aggregator
// - Concepts: single owner goroutine, aggregation, map.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import "fmt"

type Event struct {
	Key   string
	Value int
}

func main() {
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	in := make(chan Event)
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		// Defer the close so consumers using range can stop cleanly after this producer returns.
		defer close(in)
		// Range over a channel receives values until the channel is closed and drained.
		for _, e := range []Event{{"gpu", 1}, {"cpu", 2}, {"gpu", 3}} {
			in <- e
		}
	}()
	counts := map[string]int{}
	// Range over a channel receives values until the channel is closed and drained.
	for e := range in {
		counts[e.Key] += e.Value
	}
	fmt.Println(counts)
}
