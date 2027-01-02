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
- [x] Audited the existing grouped Object regressions for zero-progress, short/partial and successful writes, writer errors, invalid counts (including joined errors), queued pushback, and deferred EOF/non-EOF errors.
- [x] Confirmed the existing cases exercise pushback retention on zero/invalid progress, pushback discard after positive commit, deferred-error ordering, and fresh EOF ownership after successful writes.
- [x] No demonstrated coverage gap or production defect; avoided redundant assertions and made no source/test changes.
- [ ] Local Object/full Go tests remain unexecuted through the available GitHub repository interface; CI remains excluded.

## Initial findings
`WriteDiscardingUnread` delegates to `write(p, true)`. Empty writes are strict no-ops. For non-empty writes, the method revokes `canUnread` before the host call; after count validation, a shared endpoint drops queued pushback only when at least one byte was committed. Invalid counts return before shared pushback is cleared. Positive shared writes start a new EOF ownership epoch. This is a state-sensitive contract and needs the existing-test inventory completed before deciding whether a regression is missing.

## Status
Complete (static audit) — implementation and existing-test inventory reviewed; no source or test change justified. Runtime verification remains pending.
