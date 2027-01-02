# Increment 705 — Homogeneous numeric array late-element failure fuzz

Date: 2026-12-19
Branch: main
Status: Implementation complete; validation pending

## Objective
Exercise malformed homogeneous-number-array payloads where a valid numeric prefix is followed by an invalid element at a variable index. Existing table coverage uses a short fixed example; this fuzz target broadens prefix length, invalid dynamic types, and source positions while protecting atomic cursor/AST behavior.

## Planned work
- [x] Archived this plan before implementation.
- [x] Added bounded `FuzzParserHomogeneousArrayLateElementFailureAtomicity` to existing `parser/parser_test.go`.
- [x] Generates a bounded integer/real prefix followed by nil, string, bool, or byte-slice invalid values.
- [x] Asserts exact SyntaxError message and token start position.
- [x] Asserts zero Node, unchanged cursor/depth, stable repeated parseObject error, and unchanged parser snapshot.
- [x] Includes an all-numeric counterpart path checking every child, source spans, and exactly-one-token consumption.
- [x] Updated plan, development plan, status, and log incrementally.
- [ ] Keep formatting/tests/fuzz/race/vet/coverage pending unless actually executed; CI failure does not block development.

## Scope
No production changes unless a reproducible defect appears. Keep all parser tests in `parser/parser_test.go`.


## Implementation record
- Fuzz test commit: `43038daaf82489b726e9c13d2204f7775dcf803a`.
- No production code changes and no additional test file.
- [ ] gofmt, `go test ./parser`, `go test ./...`, active fuzzing, race, vet, and coverage remain unexecuted; no pass is claimed.
