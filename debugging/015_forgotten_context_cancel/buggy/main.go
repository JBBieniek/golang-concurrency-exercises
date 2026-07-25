package main

// Teaching notes:
// - Debugging lab - buggy: Debug Lab 015: Forgotten context cancel
// - Concepts: see README for concept list.
// - Purpose: This file is intentionally buggy. Read the comments, predict the failure mode, then compare with fixed/main.go.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"context"
	"fmt"
	"time"
)

func main() {
	// Derive a context that cancels automatically after the timeout; still call cancel to release resources.
	ctx, _ := context.WithTimeout(context.Background(), time.Second) // BUG: cancel not called; resources released only after timeout.
	_ = ctx
	fmt.Println("BUG: call cancel when done")
}
