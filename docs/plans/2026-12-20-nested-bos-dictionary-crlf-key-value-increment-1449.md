# Increment 1449 — Nested BOS dictionary key/value operands across CRLF comments

Date: 2026-12-20
Branch: `main`

## Goal
Extend Increment 1448's proven BOS key/value and CRLF-comment behavior into a nested dictionary. Verify that binary operands inside an inner dictionary retain pair order and exact positions, while parsing resumes through the inner close delimiter and subsequent outer dictionary pair.

## Planned work
- [x] Confirm Increment 1448 CI #3642 passed all hosted validation gates.
- [x] Review existing grouped Parser coverage; nested BOS dictionaries and CRLF continuation exist independently, but no focused regression combines both in key and value positions within an inner dictionary.
- [x] Archive this plan before source changes.
- [ ] Add a public `ParseSource` integration test to existing `parser/parser_test.go` with a nested dictionary containing BOS key and value operands separated by CRLF comments for variants 128–131.
- [ ] Assert outer/inner dictionary structure, BOS decoded values, pair order, BOS wrapper spans, and following inner/outer ASCII pairs.
- [ ] Run hosted CI on the final source SHA; diagnose and fix any formatting, compile, test, coverage, Race, Fuzz, or Vet failure.
- [ ] Update this plan and development plan/status/log with final validation and completion state.

## Constraints
- Work directly on `main`; do not create feature branches.
- Keep related Parser tests in `parser/parser_test.go`; do not add test files.
- No production changes unless the regression demonstrates an implementation defect.
- Hosted CI is the validation source; do not claim local test execution.
- CI failures do not block continued development, but must be diagnosed and corrected.

## Acceptance
- All four BOS variants preserve inner dictionary key/value pairing and values.
- CRLF comments do not consume, reorder, or merge inner dictionary operands.
- Inner dictionary close and following outer ASCII pair parse correctly.
- BOS wrappers and inner/outer ASCII operands retain exact byte/line/column positions.
- Final hosted CI passes gofmt, `go test ./...`, Lexer/Parser 100% statement coverage and gate, Race, all configured Fuzz targets, and Vet.


## Implementation progress
- [x] Added `TestParseSourceNestedBOSDictionaryOperandsAcrossCRLFCommentsPreservesPairs` to existing `parser/parser_test.go`.
- [x] Covered BOS key/value operands in a nested dictionary for variants 128–131, with CRLF comments between the binary operands.
- [x] Asserted outer/inner dictionary structure, values 17/29, BOS wrapper positions, and following `/inside 41` and `/outer 53` source positions.
- [x] No production changes and no new test files.
- Source commit: `c7c399f2400e21fdeca7a608deaa2bcbce3b7a1e`.
- [ ] Hosted CI validation pending; do not close until all gates pass.


## CI formatting correction
- [x] CI #3643 (run `50637605534`) identified two extra blank lines before the appended test comment; the test step was skipped, so this run is not accepted as green.
- [x] Removed the extra blank lines in source commit `36458c693dae10eb866f27cffd8ac4fbdff878e3`.
- [ ] Validate the formatting-fix source commit through every hosted CI gate.


## Final hosted CI validation
- [x] CI #3644 (run `50637676405`) completed successfully on formatting-fix source SHA `36458c693dae10eb866f27cffd8ac4fbdff878e3`.
- [x] Passed gofmt, `go test ./...`, Lexer and Parser 100.0% statement coverage and gate, Race, all three configured Fuzz targets, Vet, diagnostics upload, and job completion.
- [x] Closed Increment 1449; no production changes and no new test files.
