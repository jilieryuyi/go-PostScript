# Increment 1669 — BOS malformed-record Next/All parity

## Goal
Verify that malformed BOS object records produce identical diagnostics and cursor state through the incremental `Next()` API and aggregate `All()` API.

## Scope
- Extend the existing malformed BOS record-field test in `lexer/lexer_test.go`.
- Cover big-endian and little-endian BOS encodings.
- Compare errors, source positions, and cursor positions for all malformed scalar/reference fields and the unused tag-byte invariant.
- Keep the existing test organization; do not add a new test file.

## Implementation and validation
- [x] Exercise each malformed record-field case through `Next()` and `All()`.
- [x] Assert error type/message and BOS-introducer position.
- [x] Assert both APIs stop at the normal-header boundary after decode failure.
- [x] Cover the non-zero unused tag byte through both APIs.
- [ ] Run gofmt and targeted Lexer tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser 100% coverage gates.
- [ ] Reconcile hosted CI; fix evidenced failures and continue development.

## Progress
Parity assertions committed directly to `main`. Hosted CI is queued; local Go execution is unavailable in this GitHub-only editing session.
