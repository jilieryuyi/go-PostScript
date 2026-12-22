# Increment 2495 — WriteDiscardingUnread shared-endpoint transition audit

## Goal
Complete the next Object/File audit after Increment 2494, concentrating on the distinction between ordinary shared writes and writes that intentionally discard wrapper-level unread state.

## Constraints
- Work directly on `main`.
- Keep all Object regressions in `object/object_test.go`; do not create another test file.
- Ignore CI results.
- Do not claim Go tests passed unless executed locally.

## Scope and checklist
- [x] Read the current `File.write` / `WriteDiscardingUnread` implementation on `main`.
- [x] Confirm zero-length writes return before changing unread eligibility or queued pushback.
- [x] Confirm discard-unread attempts revoke `canUnread` before invoking the host writer, while invalid host counts preserve shared queued pushback.
- [ ] Audit existing grouped Object tests for the full result matrix: valid zero progress, short write, full write, writer error with/without committed bytes, invalid count with/without error, and deferred EOF/non-EOF error.
- [ ] Add only demonstrably missing cases to `object/object_test.go`, keeping assertions focused on pushback delivery, unread eligibility, deferred terminal state, and byte ordering.
- [ ] Review any discovered mismatch before changing production code.
- [ ] Record exact local test execution if a Go execution environment becomes available; CI remains excluded.

## Initial findings
`WriteDiscardingUnread` delegates to `write(p, true)`. Empty writes are strict no-ops. For non-empty writes, the method revokes `canUnread` before the host call; after count validation, a shared endpoint drops queued pushback only when at least one byte was committed. Invalid counts return before shared pushback is cleared. Positive shared writes start a new EOF ownership epoch. This is a state-sensitive contract and needs the existing-test inventory completed before deciding whether a regression is missing.

## Status
In progress — implementation inspection complete; regression inventory and any justified test additions remain.
