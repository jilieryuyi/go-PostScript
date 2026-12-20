# Increment 1448 — BOS dictionary operands across CRLF comments

Date: 2026-12-20
Branch: `main`

## Goal
Exercise Binary Object Sequence envelopes in both dictionary key and value positions in one public ASCII source, with CRLF-terminated comments between the operands. Verify that comments preserve dictionary operand pairing, source order, decoded values, and exact source spans for every BOS byte-order token variant (128–131).

## Planned work
- [x] Confirm Increment 1447 CI #3640 (run `50619021833`) passed on source SHA `00454758f273f95b0489a4a455f88944c868ffd8`.
- [x] Inspect existing grouped Parser tests for BOS dictionary key/value positions and CRLF comment transitions.
- [x] Archive this plan before changing source.
- [ ] Add a public `ParseSource` regression in existing `parser/parser_test.go` covering BOS key and value operands separated by CRLF comments for variants 128–131.
- [ ] Assert dictionary pair order, decoded integer values, exact BOS wrapper spans, and the following ASCII key/value pair.
- [ ] Run hosted CI on the final source SHA; diagnose and fix any formatting, compile, test, coverage, Race, Fuzz, or Vet failure.
- [ ] Update this plan and the development plan/status/log with final validation and completion state.

## Constraints
- Work directly on `main`; do not create feature branches.
- Keep related Parser tests in `parser/parser_test.go`; do not add test files.
- No production changes unless the regression demonstrates a real implementation defect.
- Hosted CI is the validation source; do not claim local test execution.
- CI failures do not block continued development, but must be diagnosed and corrected.

## Acceptance
- All four BOS variants preserve the same dictionary key/value pairing.
- CRLF comments do not consume, reorder, or merge adjacent BOS/ASCII operands.
- BOS wrappers and following ASCII operands retain exact byte/line/column positions.
- Final hosted CI passes gofmt, `go test ./...`, Lexer/Parser 100% statement coverage and gate, Race, all configured Fuzz targets, and Vet.


## Implementation progress
- [x] Added `TestParseSourceBOSDictionaryOperandsAcrossCRLFCommentsPreservesPairs` to the existing `parser/parser_test.go`.
- [x] Covered BOS key/value operands for token variants 128–131 with CRLF-terminated comments between each binary operand and the following ASCII pair.
- [x] Asserted integer values 17/29, dictionary operand order, exact BOS wrapper positions, and trailing `/after 31` positions.
- [x] No production changes and no new test files.
- Source commit: `568e1013a4fbdf230c3a4f080840fa593dc063b2`.
- [ ] Hosted CI validation pending; do not mark complete until all gates pass.


## CI formatting correction
- [x] CI #3641 (run `50637128226`) identified a gofmt failure before the test step; the full test step was skipped. Coverage collection/gate and Race completed successfully, but this run is not accepted as a green validation.
- [x] Traced the formatting issue to an extra blank line immediately before the newly appended test and removed it in commit `ee46f2e3661807eac6e93d742540985f39c42181`.
- [ ] Run all hosted CI gates against the formatting-fix source commit before closing Increment 1448.


## Validation closure
- [x] CI #3642 (run `50637269780`) completed successfully on final source SHA `ee46f2e3661807eac6e93d742540985f39c42181`.
- [x] Passed gofmt, `go test ./...`, Lexer and Parser 100.0% statement coverage and gate, Race, all three configured Fuzz targets, and Vet.
- [x] Closed Increment 1448; no production changes and no new test files.
