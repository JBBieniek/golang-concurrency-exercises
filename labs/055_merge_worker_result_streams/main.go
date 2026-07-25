package main

// Teaching notes:
// - Implementation lab: Lab 055: Merge worker result streams
// - Concepts: fan-in, merge, WaitGroup.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
)

func gen(prefix string, n int) <-chan string {
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	out := make(chan string)
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		// Defer the close so consumers using range can stop cleanly after this producer returns.
		defer close(out)
		for i := 1; i <= n; i++ {
			out <- fmt.Sprintf("%s-%d", prefix, i)
		}
	}()
	return out
}

func merge(chs ...<-chan string) <-chan string {
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	out := make(chan string)
	// WaitGroup is a lifecycle counter: Add before starting work, Done when a worker exits, Wait to block until all workers are done.
	var wg sync.WaitGroup
	// Register one unit of work before launching the goroutine; doing this inside the goroutine can race with Wait.
	wg.Add(len(chs))
	// Range over a channel receives values until the channel is closed and drained.
	for _, ch := range chs {
		ch := ch
		// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
		go func() {
			// Defer Done so the WaitGroup is decremented on every return path from this goroutine.
			defer wg.Done()
			// Range over a channel receives values until the channel is closed and drained.
			for v := range ch {
				out <- v
			}
		}()
	}
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() { wg.Wait(); close(out) }()
	return out
}

func main() {
	// Range over a channel receives values until the channel is closed and drained.
	for v := range merge(gen("a", 3), gen("b", 3)) {
		fmt.Println(v)
	}
}
