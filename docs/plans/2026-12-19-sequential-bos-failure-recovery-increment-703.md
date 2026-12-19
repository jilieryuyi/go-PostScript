# Increment 703 — Sequential BOS failure isolation with trailing recovery

Date: 2026-12-19
Branch: main
Status: Planned

## Objective
Extend sequential BOS isolation beyond the existing two-token success/failure case: place a valid BOS token before a malformed BOS token and another valid BOS token after it. Verify the failed middle token does not advance the cursor, mutate either successful expansion, or contaminate a later independent parse when the caller explicitly advances past the failed token.

## Planned work
- [ ] Archive this plan before implementation.
- [ ] Add one bounded fuzz target to existing `parser/parser_test.go` for valid/malformed/valid BOS token sequences.
- [ ] Vary the valid integer payloads, unsupported middle object type, and each token's source span.
- [ ] Parse the first token successfully; assert its AST and cursor.
- [ ] Parse the middle token and assert the exact positioned unsupported-object SyntaxError, zero Node, and unchanged cursor.
- [ ] Assert the current token is still the failed middle BOS token and the first AST remains unchanged.
- [ ] Explicitly advance past the failed token, parse the third BOS token, and assert its independent AST/source span and final cursor/depth.
- [ ] Keep the test in existing `parser/parser_test.go`; no new test file or production changes unless a reproducible defect appears.
- [ ] Update plan/status/log incrementally; track implementation and validation separately.
- [ ] Run gofmt, focused/full tests, fuzzing, race, vet, and coverage only in an available Go environment; do not claim unexecuted checks passed.

## Scope
This tests a three-token recovery sequence not covered by the existing two-token overlap success/failure test. It does not duplicate generic composite rollback, Parse's one-shot cache, or shared-cycle graph fuzzing.
