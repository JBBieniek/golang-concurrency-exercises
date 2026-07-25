package main

// Teaching notes:
// - Debugging lab: 043 forgotten context cancel variant 2 (fixed).
// - Purpose: This file demonstrates a safe fix; compare it with buggy/main.go and name the exact rule that changed.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"context"
	"fmt"
	"time"
)

func main() {
	// Create a context that cancels after a deadline; still call cancel to free resources.
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	// Always cancel when done to release resources and wake children.
	defer cancel()
	_ = ctx
	fmt.Println("cancel will release resources")
}
