package main

// Teaching notes:
// - Implementation lab: Lab 099: Structured task group from primitives
// - Concepts: task group, first error, context.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

type Group struct {
	wg     sync.WaitGroup
	// Once guarantees one-time initialization even when many goroutines call it concurrently.
	once   sync.Once
	err    error
	cancel context.CancelFunc
}

func WithContext(parent context.Context) (*Group, context.Context) {
	// Derive a cancelable context. Calling cancel broadcasts shutdown to goroutines that observe ctx.Done().
	ctx, cancel := context.WithCancel(parent)
	return &Group{cancel: cancel}, ctx
}
func (g *Group) Go(fn func() error) {
	g.wg.Add(1)
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		defer g.wg.Done()
		if err := fn(); err != nil {
			// Once guarantees one-time initialization even when many goroutines call it concurrently.
			g.once.Do(func() { g.err = err; g.cancel() })
		}
	}()
}
func (g *Group) Wait() error { g.wg.Wait(); g.cancel(); return g.err }

func main() {
	g, ctx := WithContext(context.Background())
	for i := 0; i < 3; i++ {
		i := i
		g.Go(func() error {
			if i == 1 {
				return errors.New("fail")
			}
			// select waits until one case can proceed. This is how Go code combines channels, cancellation, and timeouts.
			select {
			// Context cancellation path: return promptly so this goroutine does not leak after cancellation or timeout.
			case <-ctx.Done():
				return ctx.Err()
			default:
				return nil
			}
		})
	}
	fmt.Println(g.Wait())
}
