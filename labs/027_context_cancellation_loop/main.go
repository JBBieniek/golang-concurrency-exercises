package main

// Teaching notes:
// - Implementation lab: Lab 027: Context cancellation loop
// - Concepts: context, cancel, cooperative shutdown.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"context"
	"fmt"
	"time"
)

func worker(ctx context.Context) {
	for {
		// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
		select {
		// Context cancellation path: return promptly so this goroutine does not leak after cancellation or timeout.
		case <-ctx.Done():
			fmt.Println("stop:", ctx.Err())
			return
		// Timeout path. Useful for examples/tests; in larger code prefer context.WithTimeout when cancellation must propagate.
		case <-time.After(50 * time.Millisecond):
			fmt.Println("tick")
		}
	}
}

func main() {
	// Derive a cancelable context. Calling cancel broadcasts shutdown to goroutines that observe ctx.Done().
	ctx, cancel := context.WithCancel(context.Background())
	// Start work concurrently in a new goroutine. The caller continues immediately.
	go worker(ctx)
	time.Sleep(130 * time.Millisecond)
	cancel()
	time.Sleep(20 * time.Millisecond)
}
