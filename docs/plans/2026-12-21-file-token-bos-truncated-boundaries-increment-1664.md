# Increment 1664 — Truncated BOS file-token boundaries

## Goal
Expand file-token coverage for EOF at each stage of a normal BOS header and object record, verifying consistent error and cleanup behavior.

## Scope
- Truncated type/version prefix.
- Truncated header and header-length fields.
- Truncated object-record prefix and payload.
- Reuse existing `TestTokenFileOperatorTruncatedBOSIsAtomic` in `vm/vm_test.go`.

## Implementation and validation
- [x] Extend the existing table with six truncation boundaries.
- [x] Reuse existing assertions for returned error and operand-stack atomicity.
- [x] Verify file closure and exactly-once underlying close for each EOF case.
- [x] Keep tests in existing vm/vm_test.go.
- [ ] Run gofmt and targeted VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser 100% coverage gates.
- [ ] Reconcile hosted CI; fix evidenced failures and continue development.

## Progress
Test expansion and plan committed directly to `main`. Hosted CI is still queued; local test execution is unavailable in this GitHub-only editing session.
