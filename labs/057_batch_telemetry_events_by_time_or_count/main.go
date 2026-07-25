package main

// Teaching notes:
// - Implementation lab: Lab 057: Batch telemetry events by time or count
// - Concepts: batching, timer, size threshold.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"time"
)

func batch(in <-chan int, size int, maxWait time.Duration) <-chan []int {
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	out := make(chan []int)
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		// Defer the close so consumers using range can stop cleanly after this producer returns.
		defer close(out)
		// Timer fires once. Stop or drain it carefully if you reset/reuse it.
		timer := time.NewTimer(maxWait)
		defer timer.Stop()
		var b []int
		flush := func() {
			if len(b) > 0 {
				out <- b
				b = nil
			}
		}
		for {
			// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
			select {
			case v, ok := <-in:
				if !ok {
					flush()
					return
				}
				b = append(b, v)
				if len(b) >= size {
					flush()
					if !timer.Stop() {
						// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
						select {
						case <-timer.C:
						default:
						}
					}
					timer.Reset(maxWait)
				}
			case <-timer.C:
				flush()
				timer.Reset(maxWait)
			}
		}
	}()
	return out
}

func main() {
	// Unbuffered channel: send and receive rendezvous. A send blocks until a receiver is ready, and vice versa.
	in := make(chan int)
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		// Defer the close so consumers using range can stop cleanly after this producer returns.
		defer close(in)
		for i := 1; i <= 7; i++ {
			in <- i
			time.Sleep(20 * time.Millisecond)
		}
	}()
	// Range over a channel receives values until the channel is closed and drained.
	for b := range batch(in, 3, 70*time.Millisecond) {
		fmt.Println(b)
	}
}
