# Increment 923 — minimum valid cross-line source-coordinate deltas

Date: 2026-12-19
Branch: main
Module: parser

## Goal
Close the boundary gap in parser source-coordinate validation: when line delta is positive, byte-offset delta equal to line delta is the minimum accepted value. Cover both within-token spans and adjacent-token boundaries.

## Design
- Extend the existing source-coordinate acceptance test in parser/parser_test.go with a multi-line span where offset delta equals line delta.
- Add an adjacent-token case where the previous token end and next token start advance by exactly one byte and one line.
- Include a multi-line minimum-delta case with more than one line transition.
- Assert successful Parse and AST token order/source positions.

## Acceptance
- [x] Archived plan before implementation.
- [x] Regression tests remain in existing `parser/parser_test.go`.
- [x] Covered exact minimum cross-line delta within one token, including three line transitions.
- [x] Covered exact minimum cross-line delta between adjacent tokens, for both one and multiple line transitions.
- [x] Covered multiple line transitions at the exact minimum delta.
- [x] No production changes and no additional test file.
- [x] No push workflow runs were associated with test commit `2da9490b34d218d6778f7dd11a23b06e630351d7` at lookup time.
- [ ] Local gofmt, focused Parser tests, `go test ./...`, race, vet, and coverage remain unexecuted; no pass or coverage percentage is claimed.

## Validation
- Run gofmt, focused Parser tests, go test ./..., race, vet, and coverage when a Go runtime is available.
- Otherwise record checks as unexecuted and do not claim passing tests or coverage.
