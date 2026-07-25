package main

// Teaching notes:
// - Implementation lab: Lab 028: Context timeout around operation
// - Concepts: context, timeout, deadline.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"context"
	"fmt"
	"time"
)

func slow(ctx context.Context) error {
	// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
	select {
	// Timeout path. Useful for examples/tests; in larger code prefer context.WithTimeout when cancellation must propagate.
	case <-time.After(300 * time.Millisecond):
		return nil
	// Context cancellation path: return promptly so this goroutine does not leak after cancellation or timeout.
	case <-ctx.Done():
		return ctx.Err()
	}
}
func main() {
	// Derive a context that cancels automatically after the timeout; still call cancel to release resources.
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	// Always call cancel when the operation is done; it releases timer/resources and wakes child goroutines.
	defer cancel()
	fmt.Println(slow(ctx))
}
