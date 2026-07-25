package main

// Teaching notes:
// - Implementation lab: Lab 048: Simple dependency scheduler
// - Concepts: DAG, dependencies, scheduler.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import "fmt"

func main() {
	deps := map[string][]string{"test": {"build"}, "deploy": {"test"}, "build": nil}
	done := map[string]bool{}
	for len(done) < len(deps) {
		progressed := false
		// Range over a channel receives values until the channel is closed and drained.
		for task, ds := range deps {
			if done[task] {
				continue
			}
			ready := true
			// Range over a channel receives values until the channel is closed and drained.
			for _, d := range ds {
				if !done[d] {
					ready = false
				}
			}
			if ready {
				fmt.Println("run", task)
				done[task] = true
				progressed = true
			}
		}
		if !progressed {
			panic("cycle")
		}
	}
}
