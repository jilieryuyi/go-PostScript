# Increment 702 — BOS failure rollback across ASCII composite kinds

Date: 2026-12-19
Branch: main
Status: Implementation complete; validation pending

## Objective
Exercise the failure boundary where a BOS token appears inside an ASCII Array, Procedure, or Dictionary and its referenced object record is unsupported. Verify the error propagates without leaking cursor/depth state and that the parser's one-shot Parse cache returns the same failure on repeated calls.

## Planned work
- [x] Archived this plan before implementation.
- [x] Added bounded `FuzzParserBOSFailureRollbackAcrossASCIIComposites` to existing `parser/parser_test.go`; selectors cover the three ASCII enclosing kinds and nested-vs-direct layouts.
- [x] Constructed a BOS sequence with one declared Array root referencing an unsupported object record, producing a deterministic materialization error.
- [x] Asserted positioned SyntaxError, exact error message, nil Program, cursor rollback to non-zero entry position, and depth restoration.
- [x] Called Parse again and asserted cached error identity and unchanged parser state.
- [x] Preserved a valid following operand and asserted rollback leaves the parser at the original outer opener.
- [x] Kept the fuzz target in the existing Parser test file; no new test file or production changes.
- [x] Updated plan, status, and development log; implementation and validation are tracked separately.
- [ ] Run gofmt, focused/full tests, fuzzing, race, vet, and coverage only in an available Go environment; do not claim unexecuted checks passed.

## Scope
This increment focuses only on the BOS materialization-error rollback and Parse cache boundary across ASCII enclosing kinds. It does not duplicate generic composite rollback, malformed BOS metadata, or successful BOS nesting coverage.

## Implementation record
- Fuzz test commit: `23f3fe25b026da04e4c7e148d26484f7d00bba1c`.
- Coverage dimensions: Array/Procedure/Dictionary; nested and direct container; unsupported object types; non-zero entry cursor; repeated Parse cache.
- No production code changes and no additional test file.
- [ ] gofmt, focused/full tests, active fuzzing, race, vet, and coverage remain unexecuted; no pass is claimed.

## CI observation
- No workflow run was returned for the fuzz test commit at the time of review. No test result is inferred.
