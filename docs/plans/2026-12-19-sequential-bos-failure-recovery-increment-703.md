# Increment 703 — Sequential BOS failure isolation with trailing recovery

Date: 2026-12-19
Branch: main
Status: Implementation complete; validation pending

## Objective
Extend sequential BOS isolation beyond the existing two-token success/failure case: place a valid BOS token before a malformed BOS token and another valid BOS token after it. Verify the failed middle token does not advance the cursor, mutate either successful expansion, or contaminate a later independent parse when the caller explicitly advances past the failed token.

## Planned work
- [x] Archived this plan before implementation.
- [x] Added bounded `FuzzParserSequentialBOSFailureRecovery` to existing `parser/parser_test.go` for valid/malformed/valid BOS token sequences.
- [x] Varies valid integer payloads, unsupported middle object type, and all three token source spans.
- [x] Parses the first token successfully and asserts its AST and cursor.
- [x] Parses the middle token and asserts the exact positioned unsupported-object SyntaxError, zero Node, and unchanged cursor.
- [x] Asserts the current token remains the failed middle BOS token and the first AST remains unchanged.
- [x] Explicitly advances past the failed token, parses the third BOS token, and asserts its independent AST/source span and final cursor/depth.
- [x] Kept the fuzz target in existing `parser/parser_test.go`; no new test file or production changes.
- [x] Updated plan, status, and development log; implementation and validation are tracked separately.
- [ ] Run gofmt, focused/full tests, fuzzing, race, vet, and coverage only in an available Go environment; do not claim unexecuted checks passed.

## Scope
This tests a three-token recovery sequence not covered by the existing two-token overlap success/failure test. It does not duplicate generic composite rollback, Parse's one-shot cache, or shared-cycle graph fuzzing.

## Implementation record
- Fuzz test commit: `3b1e00cc278ca787bb837d6ef625be9206a41ec6`.
- Zero-node assertion correction: `650f744bbdaef0afa1b97d06969a4d2abb9360e3`.
- Sequence: valid BOS -> unsupported middle BOS -> valid BOS; the third is parsed only after explicit caller advancement past the failed token.
- No production code changes and no additional test file.
- [ ] gofmt, focused/full tests, active fuzzing, race, vet, and coverage remain unexecuted; no pass is claimed.

## CI observation
- No workflow run was returned for the final fuzz test commit at the time of review. No test result is inferred.
