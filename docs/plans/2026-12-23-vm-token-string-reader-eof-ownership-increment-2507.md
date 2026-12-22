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
- [x] Locate existing `TestTokenThenStringReadersPreserveDeferredEOFWithoutClosingFile`, which already directly covers token followed by both string readers on data+EOF input; the original gap assessment was too broad.
- [x] Reuse the existing grouped token/string-reader regression rather than add a duplicate test.
- [x] Strengthen the existing regression to also assert that the caller's destination string remains unchanged after deferred EOF.
- [x] Update root and docs development plans, log, and status.
- [ ] Run focused VM tests and full Go suite locally; the connected GitHub interface does not expose a local Go shell, so runtime verification remains pending.

## Expected behavior
The token operator may leave deferred data EOF for the next operation after completing a token. That EOF belongs to token's completed stream boundary, not to the subsequent string reader. Both string readers must return an empty substring and false without closing the file; explicit Close remains responsible for the host closer.

## Status
Complete (static source audit and existing regression refinement) — existing coverage already asserted token-to-string-reader EOF ownership for both readers; added the missing destination-preservation assertion without duplicating test cases. Runtime verification remains pending.
