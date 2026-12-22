# Increment 2238 — String-reader EOF ownership after partial consumption

Date: 2026-12-22  
Branch: main

## Problem
The VM string readers must distinguish an EOF reached after consuming input in the current operation from an EOF observed at the beginning of a later operation. The former closes the file; the latter must not claim ownership of an EOF left by an earlier exact-fit read. EOF inherited behind readline/token pushback also remains owned by the upstream operation.

## Changes
- In `operatorReadString` and `operatorReadHexString`, track whether the current invocation consumed at least one source byte.
- Permit EOF-triggered close only when the operation both entered without inherited deferred EOF/pushback and consumed input before observing EOF.
- Keep exact-fit behavior: filling the destination exits without probing EOF; a subsequent call beginning at EOF leaves the caller-owned file open.
- Keep bare-CR/readline pushback behavior: consuming the pushed-back byte does not transfer ownership of the deferred EOF.
- Reuse the existing grouped lifecycle regressions in `vm/vm_test.go`; no new test file.

## Plan and status
- [x] Inspect current `main` and reconcile the two reported lifecycle expectations.
- [x] Implement per-invocation input-consumption tracking in both string readers.
- [x] Commit the production change directly to `main`.
- [ ] Run focused VM lifecycle tests and `go test ./... -count=1 -v -timeout 10s` locally; attempted clone/test, but this environment cannot resolve github.com (DNS), so runtime validation remains blocked.
- [ ] Reconcile any remaining local failures from the same test run; ignore CI results as requested.

## Validation
Production commit: `d71bc13b5e323e11b42124988f042d5baeda478f`; comment/contract clarification: `77c640bab81c7290e7e35d430afc36970fa4030b`.  
Runtime test execution is pending; no passing test result is claimed.


## Superseded by Increment 2239
The per-invocation auto-close rule introduced here violated the established caller-owned file contract for `readstring` and `readhexstring`. Those operators must never close the file at EOF; see Increment 2239. The implementation from this increment is superseded.
