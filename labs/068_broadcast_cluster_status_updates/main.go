package main

// Teaching notes:
// - Implementation lab: Lab 068: Broadcast cluster status updates
// - Concepts: pub/sub, broadcast, subscriber ownership.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
)

type Bus struct {
	// Mutex protects shared mutable state. Every access to the protected state should follow the same locking rule.
	mu   sync.Mutex
	subs []chan string
}

func (b *Bus) Subscribe() <-chan string {
	b.mu.Lock()
	defer b.mu.Unlock()
	// Buffered channel: acts like a bounded queue. Sends block when full; receives block when empty.
	ch := make(chan string, 4)
	b.subs = append(b.subs, ch)
	return ch
}
func (b *Bus) Publish(msg string) {
	b.mu.Lock()
	subs := append([]chan string(nil), b.subs...)
	b.mu.Unlock()
	// Range over a channel receives values until the channel is closed and drained.
	for _, ch := range subs {
		ch <- msg
	}
}
func (b *Bus) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	// Range over a channel receives values until the channel is closed and drained.
	for _, ch := range b.subs {
		// Closing signals that no more values will be sent. Usually only the sending/owner goroutine should close a channel.
		close(ch)
	}
	b.subs = nil
}

func main() {
	var b Bus
	a := b.Subscribe()
	c := b.Subscribe()
	b.Publish("node healthy")
	fmt.Println(<-a, "|", <-c)
	b.Close()
}
