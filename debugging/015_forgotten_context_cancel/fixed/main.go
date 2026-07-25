package main

// Teaching notes:
// - Debugging lab - fixed: Debug Lab 015: Forgotten context cancel
// - Concepts: see README for concept list.
// - Purpose: This file shows one safe fix. Focus on the lifecycle/ownership rule that changed from the buggy version.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"context"
	"fmt"
	"time"
)

func main() {
	// Derive a context that cancels automatically after the timeout; still call cancel to release resources.
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	// Always call cancel when the operation is done; it releases timer/resources and wakes child goroutines.
	defer cancel()
	_ = ctx
	fmt.Println("cancel will release resources")
}
