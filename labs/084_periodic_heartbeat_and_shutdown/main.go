package main

// Teaching notes:
// - Implementation lab: Lab 084: Periodic heartbeat and shutdown
// - Concepts: ticker, periodic work, resource cleanup.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"time"
)

func main() {
	// Ticker emits periodic events. Always Stop it when done to release resources.
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	deadline := time.After(220 * time.Millisecond)

	for {
		// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
		select {
		case t := <-ticker.C:
			fmt.Println("tick", t.Format("15:04:05.000"))
		case <-deadline:
			fmt.Println("done")
			return
		}
	}
}
