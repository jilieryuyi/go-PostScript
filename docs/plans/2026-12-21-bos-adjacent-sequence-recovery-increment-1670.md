# Increment 1670 — Adjacent BOS sequence recovery

## Goal
Validate lexer boundaries and recovery when a valid BOS sequence is immediately followed by a malformed BOS sequence.

## Scope
- Reuse the existing `lexer/lexer_test.go` test suite.
- Cover all four BOS token variants (big/little endian, standard/native real).
- Cover normal and extended headers.
- Verify the first sequence is fully consumed, the second error points to its introducer, and recovery resumes at the second sequence payload.
- Exercise both incremental `Next()` and aggregate `All()` recovery.

## Implementation and validation
- [x] Add adjacent valid/malformed BOS integration coverage (4 variants × 2 header forms).
- [x] Assert first-token boundaries and second-sequence diagnostic position.
- [x] Assert cursor remains at the malformed sequence payload and subsequent ASCII tokens are recovered.
- [x] Verify `All()` reports no partial token list on error and can resume cleanly.
- [x] Keep coverage in `lexer/lexer_test.go`; no new test file.
- [ ] Run gofmt and targeted Lexer tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser 100% coverage gates.
- [ ] Reconcile hosted CI; fix evidenced failures and continue development.

## Progress
Test matrix and plan committed directly to `main`. Hosted CI is still queued; local Go execution is unavailable in this GitHub-only editing session.
