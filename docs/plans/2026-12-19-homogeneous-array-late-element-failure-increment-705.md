# Increment 705 — Homogeneous numeric array late-element failure fuzz

Date: 2026-12-19
Branch: main
Status: Planned

## Objective
Exercise malformed homogeneous-number-array payloads where a valid numeric prefix is followed by an invalid element at a variable index. Existing table coverage uses a short fixed example; this fuzz target broadens prefix length, invalid dynamic types, and source positions while protecting atomic cursor/AST behavior.

## Planned work
- [ ] Archive this plan before implementation.
- [ ] Add one bounded fuzz target to existing `parser/parser_test.go`.
- [ ] Generate a bounded valid prefix of integer/real values followed by one invalid element selected from nil, string, bool, and unsupported composite payload types.
- [ ] Assert exact SyntaxError message and token start position.
- [ ] Assert zero Node, unchanged cursor/depth, stable repeated parseObject error, and unchanged parser snapshot.
- [ ] Include a valid counterpart path to ensure a fully numeric array materializes every child and consumes exactly one token.
- [ ] Update plan, development plan, status, and log incrementally.
- [ ] Keep formatting/tests/fuzz/race/vet/coverage pending unless actually executed; CI failure does not block development.

## Scope
No production changes unless a reproducible defect appears. Keep all parser tests in `parser/parser_test.go`.
