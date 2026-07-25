package main

// Teaching notes:
// - Debugging lab: 043 forgotten context cancel variant 2 (buggy).
// - Purpose: This file is intentionally broken; identify the lifecycle/ownership/synchronization bug before checking the fixed version.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"context"
	"fmt"
	"time"
)

func main() {
	// Create a context that cancels after a deadline; still call cancel to free resources.
	ctx, _ := context.WithTimeout(context.Background(), time.Second) // BUG: cancel not called; resources released only after timeout.
	_ = ctx
	fmt.Println("BUG: call cancel when done")
}
