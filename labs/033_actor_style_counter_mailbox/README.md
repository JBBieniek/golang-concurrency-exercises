# Lab 033: Actor-style counter mailbox

## Goal
Build and understand this concurrency pattern. Read the code, run it, then modify it using the tweak list.

## Concepts
- actor model
- mailbox
- state ownership

## Run
```bash
make run-lab LAB=033
# or
cd labs/033_actor_style_counter_mailbox && go run .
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
