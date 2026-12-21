# Increment 1754 — Writer failures invalidate unread eligibility

## Goal
Ensure File.Write attempts invalidate the prior Read history required by UnreadByte, even when the underlying Write fails.

## Regression coverage
- Read one byte from a ReadWrite File.
- Attempt a Write that returns a short write, an explicit error, or an invalid negative count.
- Assert UnreadByte is rejected after each failed Write attempt.
- Keep cases in object/object_test.go.

## Acceptance
- [x] Regression tests committed to main.
- [x] Development plan, status, and log updated.
- [ ] gofmt and focused tests.
- [ ] Full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Hosted CI reaches a terminal result; remediate any evidenced failure.

## Status
Regression tests committed; execution validation pending.
