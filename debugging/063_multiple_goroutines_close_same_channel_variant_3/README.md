# Debug Lab 063: Multiple goroutines close same channel variant 3

## Goal
Inspect `buggy/main.go`, explain the bug, then compare with `fixed/main.go`. Some buggy versions intentionally print a BUG message, panic/recover, or require `-race` to expose the issue.

## Run
```bash
make run-buggy LAB=063
make run-fixed LAB=063
# for race-oriented labs:
go run -race ./debugging/063_multiple_goroutines_close_same_channel_variant_3/buggy
```

## Debugging prompts
- What goroutine can block forever?
- Who owns the channel or lock?
- Is there shared mutable state?
- Does every path call `Done`, `Unlock`, `Release`, or `cancel`?
- Would `go run -race` catch this?

## Fix checklist
- Make ownership explicit.
- Add cancellation or timeout where appropriate.
- Close channels from the sender/owner side only.
- Protect shared state with mutex/atomic/channel ownership.
- Ensure lifecycle cleanup happens on all paths.
