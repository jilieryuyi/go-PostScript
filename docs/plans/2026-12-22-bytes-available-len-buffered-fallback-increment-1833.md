# Increment 1833 — BytesAvailable capability fallback

## Goal
Make BytesAvailable robust when a reader implements both Len() and Buffered(), but Len() reports an unknown negative count.

## Findings and implementation
- The previous type switch selected Len() exclusively whenever that interface existed. A negative Len() therefore masked a valid Buffered() count.
- Changed the query order to prefer a nonnegative Len() and otherwise fall back to Buffered().
- Added focused subtests in the existing object test file: Len precedence, negative-Len fallback, and pushback accounting on the fallback count.
- No new test file.

## Progress
- [x] Implement fallback behavior.
- [x] Add regression coverage for both interface-selection branches and pushback.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run race, configured fuzz, Vet, coverage, and hosted CI gates.

Status: implementation committed; validation pending.
