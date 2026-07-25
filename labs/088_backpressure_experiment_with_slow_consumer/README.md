# Lab 088: Backpressure experiment with slow consumer

## Goal
Build and understand this concurrency pattern. Read the code, run it, then modify it using the tweak list.

## Concepts
- buffered channel
- backpressure
- producer-consumer

## Run
```bash
make run-lab LAB=088
# or
cd labs/088_backpressure_experiment_with_slow_consumer && go run .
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
