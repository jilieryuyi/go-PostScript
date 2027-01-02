# Increment 1750 — Release File endpoints and buffered state on Close

## Goal
Ensure a terminally closed object.File does not retain host I/O endpoints or wrapper-level input state.

## Changes
- After attempting the underlying closer, clear reader, writer, and closer references.
- Clear shared endpoint tracking, EOF/deferred error state, pushback byte, and unread-byte metadata.
- Run cleanup regardless of Flush/Close errors while preserving the existing returned error behavior.
- Keep Access() stable because the access mode is immutable metadata.

## Tests
- Extend the existing File close lifecycle test group in object/object_test.go.
- Verify successful Close releases endpoint references and pending pushback state.
- Verify cleanup also occurs after an underlying Close error.
- Reuse the existing test file; do not add a separate test file.

## Acceptance
- [x] Source and regression tests committed to main.
- [x] Development plan, status, and log updated.
- [ ] gofmt and focused tests.
- [ ] Full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Hosted CI reaches a terminal result; remediate any evidenced failure.

## Status
Implementation committed; local execution and hosted CI validation pending.
