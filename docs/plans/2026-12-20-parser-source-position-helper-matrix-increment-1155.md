# Increment 1155 — Parser source-position helper boundary matrix

- Branch: `main`
- Scope: Direct contract tests for Parser source-position primitives.
- Rationale: The parser has many end-to-end source-position tests, but the low-level helpers `validatePositionCoordinates`, `validateOffsetCoordinateDelta`, `hasSourceCoordinates`, and `positionPrecedes` have no direct named test. A compact table-driven test will make the coordinate invariants and CRLF boundary exception explicit without adding test files.

## Tasks
- [x] Added one table-driven test to the existing `parser/parser_test.go`.
- [x] Existing `TestParserValidationHelperContracts` covers unspecified/valid and partially specified invalid coordinates.
- [x] Existing `TestParserValidationHelperContracts` covers same-line deltas and CRLF boundary cases; other parser integration tests cover multiline offsets.
- [x] Existing helper-contract tests cover coordinate completeness and position ordering.
- [ ] Run gofmt, focused test, `go test ./...`, race, vet, and coverage; only record results actually observed.
- [x] Removed the redundant Increment 1154 test and documented that the repository's existing tests already provide broader coverage.
- [x] Inspected Go CI run `50541959233` (cancelled before job allocation) and Runner Diagnostic `50541959264` (queued, job `155951619721` not started); neither is a pass.

## Acceptance criteria
All cases assert exact error/non-error outcomes; test remains grouped in `parser/parser_test.go`; no coverage percentage or test pass is claimed without execution evidence.

## Status
Plan archived before implementation; implementation and validation pending.
