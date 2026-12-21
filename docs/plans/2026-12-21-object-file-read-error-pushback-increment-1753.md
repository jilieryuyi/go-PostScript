# Increment 1753 — Verify Reader errors after pushback

## Goal
Exercise File.Read's pending-byte branch when a later underlying read returns an error, including both data-plus-error and zero-byte-plus-error results.

## Regression coverage
- Read a byte, unread it, then make the underlying shared Reader return another byte and a non-EOF error together.
- Verify the pushed-back byte and new byte are returned in order, the error is deferred, and later appended input remains readable after the error is delivered.
- Verify a zero-byte non-EOF error is likewise deferred until after the pushed-back byte is returned.
- Keep tests in object/object_test.go.

## Acceptance
- [x] Regression tests committed to main.
- [x] Development plan, status, and log updated.
- [ ] gofmt and focused tests.
- [ ] Full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Hosted CI reaches a terminal result; remediate any evidenced failure.

## Status
Regression tests committed; execution validation pending.
