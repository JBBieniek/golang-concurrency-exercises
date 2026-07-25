package main

// Teaching notes:
// - Implementation lab: Lab 079: Burst-friendly rate limiter
// - Concepts: token bucket, burst control, rate limiting.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"time"
)

func main() {
	// Buffered channel: acts like a bounded queue. Sends block when full; receives block when empty.
	bucket := make(chan struct{}, 3)
	for i := 0; i < cap(bucket); i++ {
		bucket <- struct{}{}
	}

	// Ticker emits periodic events. Always Stop it when done to release resources.
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		for range ticker.C {
			// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
			select {
			case bucket <- struct{}{}:
			default:
			}
		}
	}()

	for i := 1; i <= 8; i++ {
		<-bucket
		fmt.Println("allowed", i, time.Now().Format("15:04:05.000"))
	}
}
