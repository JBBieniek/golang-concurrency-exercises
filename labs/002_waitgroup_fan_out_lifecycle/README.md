# Lab 002: WaitGroup fan-out lifecycle

## Goal
Build and understand this concurrency pattern. Read the code, run it, then modify it using the tweak list.

## Concepts
- sync.WaitGroup
- lifecycle
- fan-out

## Run
```bash
make run-lab LAB=002
# or
cd labs/002_waitgroup_fan_out_lifecycle && go run .
```

## Tweak ideas
- Run with `go run -race .` when the lab touches shared state.
- Add sleeps in different goroutines to force different interleavings.
- Change channel buffer sizes between 0, 1, and larger values.
- Add logging before/after sends, receives, locks, unlocks, and context cancellation.

## Interview questions
- Which goroutine owns closing each channel?
- Can any goroutine leak if the consumer exits early?
- Where is backpressure applied?
- What changes if results must preserve input order?
