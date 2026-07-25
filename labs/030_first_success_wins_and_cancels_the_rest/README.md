# Lab 030: First success wins and cancels the rest

## Goal
Build and understand this concurrency pattern. Read the code, run it, then modify it using the tweak list.

## Concepts
- race pattern
- first success
- cancellation

## Run
```bash
make run-lab LAB=030
# or
cd labs/030_first_success_wins_and_cancels_the_rest && go run .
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
