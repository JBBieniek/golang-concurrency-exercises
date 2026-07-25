package main

// Teaching notes:
// - Debugging lab: 078 sync once and panic behavior variant 3 (buggy).
// - Purpose: This file is intentionally broken; identify the lifecycle/ownership/synchronization bug before checking the fixed version.
// - Read it by tracking goroutine lifetime, channel ownership, closing responsibility, locks, cancellation, and shared state.

import (
	"fmt"
	"sync"
)

func main() {
	var once sync.Once
	for i := 0; i < 2; i++ {
		func() {
			defer func() {
				if r := recover(); r != nil {
					fmt.Println("BUG: Once considered done after panic")
				}
			}()
			once.Do(func() { panic("init failed") })
		}()
	}
}
