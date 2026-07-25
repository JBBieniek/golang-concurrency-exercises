# Debug Lab 002: Missing WaitGroup Done on early return

## Goal
Inspect `buggy/main.go`, explain the bug, then compare with `fixed/main.go`. Some buggy versions intentionally print a BUG message, panic/recover, or require `-race` to expose the issue.

## Run
```bash
make run-buggy LAB=002
make run-fixed LAB=002
# for race-oriented labs:
go run -race ./debugging/002_missing_waitgroup_done_on_early_return/buggy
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
