# Increment 3620 — Parser preservation of special homogeneous real values

## Goal
Exercise Parser materialization of IEEE special values carried by homogeneous-number-array tokens, ensuring non-finite values and signed zero retain their numeric semantics in AST leaves.

## Changes
- Added TestParseHomogeneousNumberArrayPreservesSpecialRealValues to existing parser/parser_test.go.
- Covers NaN, positive infinity, negative infinity, negative zero, and positive zero.
- Checks each value is materialized as a non-executable array's Real atom and preserves the parent token's source span.
- No production code changes and no new test file.

## Validation
- Increment 3619: user reports `go test ./... -json -timeout=300s` passed completely; mark VERIFIED / 100%.
- Increment 3620: validation pending user-run Go test feedback.
- Hosted CI results are intentionally ignored.

## Progress
IMPLEMENTED / 90% — test committed to main; validation pending.
