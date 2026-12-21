# Increment 1671 — BOS recovery into a following sequence

## Goal
Verify that recovery after a malformed BOS sequence continues through ordinary PostScript tokens and correctly recognizes a subsequent valid BOS sequence.

## Scope
- Reuse `lexer/lexer_test.go`.
- Cover all four BOS token variants and both normal and extended headers.
- Exercise the chain: valid BOS, malformed BOS, recoverable ASCII integer/name, valid BOS, EOF.
- Verify both incremental `Next()` and aggregate `All()` behavior.

## Implementation and validation
- [x] Add recovery-chain integration test (4 variants × 2 header forms).
- [x] Assert first valid BOS boundaries and malformed BOS error location.
- [x] Assert recovery begins at the malformed payload and reaches the trailing valid BOS.
- [x] Assert decoded value of the trailing BOS and final EOF position.
- [x] Verify `All()` can resume after returning a lexical error.
- [x] Keep tests in `lexer/lexer_test.go`; no new test file.
- [x] Normalize the new grouped test's Go formatting before CI validation.
- [ ] Run targeted Lexer tests, full tests, race, configured fuzz jobs, Vet, and Lexer/Parser 100% coverage gates.
- [ ] Reconcile hosted CI; fix evidenced failures and continue.

## Progress
Implementation committed directly to `main`. Formatting follow-up committed as `44982df`. Hosted CI for the latest main head is pending runner allocation; local Go execution is unavailable in this GitHub-only editing session.
