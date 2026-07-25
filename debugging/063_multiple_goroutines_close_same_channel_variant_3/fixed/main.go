package main

// Teaching notes:
// - Debugging lab: 063 multiple goroutines close same channel variant 3 (fixed).
// - Purpose: This file demonstrates a safe fix; compare it with buggy/main.go and name the exact rule that changed.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"fmt"
	"sync"
)

func main() {
	// Unbuffered channel: send and receive rendezvous; one side blocks until the other is ready.
	ch := make(chan int)
	var once sync.Once
	safeClose := func() { once.Do(func() { close(ch) }) }
	safeClose()
	safeClose()
	fmt.Println("closed exactly once")
}
