package main

// Teaching notes:
// - Implementation lab: Lab 046: Async logger with graceful close
// - Concepts: async logger, mailbox, graceful shutdown.
// - Purpose: This is teaching/laboratory code. It favors clarity and visible synchronization over production compactness.
// - While reading, track: which goroutine owns each channel, who closes it, how work stops, and what would leak if a receiver exits early.

import (
	"fmt"
	"sync"
)

type Logger struct {
	ch chan string
	wg sync.WaitGroup
}

func NewLogger() *Logger {
	// Buffered channel: acts like a bounded queue. Sends block when full; receives block when empty.
	l := &Logger{ch: make(chan string, 8)}
	l.wg.Add(1)
	// Start a goroutine: this function runs concurrently with the caller. Make sure it has a clear exit path.
	go func() {
		defer l.wg.Done()
		// Range over a channel receives values until the channel is closed and drained.
		for msg := range l.ch {
			fmt.Println("LOG:", msg)
		}
	}()
	return l
}
func (l *Logger) Log(msg string) { l.ch <- msg }
func (l *Logger) Close()         { close(l.ch); l.wg.Wait() }
func main()                      { l := NewLogger(); l.Log("node started"); l.Log("node healthy"); l.Close() }
