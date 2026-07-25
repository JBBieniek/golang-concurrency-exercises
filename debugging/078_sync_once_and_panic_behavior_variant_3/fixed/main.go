package main

// Teaching notes:
// - Debugging lab: 078 sync once and panic behavior variant 3 (fixed).
// - Purpose: This file demonstrates a safe fix; compare it with buggy/main.go and name the exact rule that changed.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"fmt"
	"sync"
)

func main() {
	var once sync.Once
	var initErr error
	once.Do(func() { initErr = fmt.Errorf("return error instead of panic") })
	fmt.Println(initErr)
}
