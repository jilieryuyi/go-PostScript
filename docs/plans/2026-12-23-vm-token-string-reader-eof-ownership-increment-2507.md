# Increment 2507 — VM Token to string-reader EOF ownership

## Goal
Verify EOF ownership when the file `token` operator completes a token from a data+EOF stream and a later `readstring` or `readhexstring` observes that deferred EOF.

## Constraints
- Work directly on `main`.
- Keep related VM file-operator regressions together in `vm/vm_test.go`; do not add a test file or fixture.
- Preserve production behavior unless a reproducible defect is demonstrated.
- Ignore CI results; report runtime verification only when actually run locally.

## Checklist
- [x] Inspect `scanFileToken` EOF branches and its `token` EOF-origin marking.
- [x] Inspect `operatorReadString` and `operatorReadHexString` inherited EOF ownership handling.
- [x] Confirm existing VM coverage exercises readline-to-string-reader EOF ownership, but no direct token-to-string-reader EOF ownership case.
- [ ] Add one table-driven regression for token followed by readstring/readhexstring using data+EOF input.
- [ ] Assert token result, subsequent empty substring/false result, unchanged file-open state, and no premature host Close.
- [ ] Update root and docs development plans, log, and status.
- [ ] Run focused VM tests and full Go suite locally if available; otherwise keep runtime verification pending.

## Expected behavior
The token operator may leave deferred data EOF for the next operation after completing a token. That EOF belongs to token's completed stream boundary, not to the subsequent string reader. Both string readers must return an empty substring and false without closing the file; explicit Close remains responsible for the host closer.

## Status
In progress — source audit complete; grouped regression and documentation updates pending.
