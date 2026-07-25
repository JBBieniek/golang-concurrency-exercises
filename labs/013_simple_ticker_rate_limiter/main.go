package main

// Teaching notes:
// - Implementation lab: Lab 013: Simple ticker rate limiter
// - Concepts: rate limiting, ticker.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"time"
)

func main() {
	// Ticker emits periodic events. Always Stop it when done to release resources.
	limiter := time.NewTicker(80 * time.Millisecond)
	defer limiter.Stop()

	for i := 1; i <= 5; i++ {
		<-limiter.C
		fmt.Println("request", i, "at", time.Now().Format("15:04:05.000"))
	}
}
