# Increment 1447 — Multiple BOS values separated by CRLF comments

Date: 2026-12-20
Branch: `main`

## Goal
Exercise repeated BOS envelopes as dictionary values in one nested public source, with CRLF-terminated comments between each binary operand and subsequent ASCII dictionary entries. Verify that each binary wrapper keeps its own exact source span and that key/value ordering survives repeated binary-to-ASCII transitions.

## Planned work
- [x] Confirm Increment 1446 CI #3639 (run `50618747948`) passed all gates on source SHA `12e56a50cac0fa03027a128d09218005446885fd`.
- [x] Inspect existing interleaved BOS roots, dictionary BOS values, and CRLF comment coverage; keep the new case in `parser/parser_test.go`.
- [x] Archive this plan before source changes.
- [ ] Add a public `ParseSource` case with two distinct BOS values in one nested ASCII dictionary, separated by CRLF-terminated comments and ASCII key/value pairs.
- [ ] Assert both BOS wrapper byte/line/column spans, decoded values, dictionary pair order, and the trailing ASCII sibling.
- [x] Hosted CI #3640 (run `50619021833`, final source SHA `00454758f273f95b0489a4a455f88944c868ffd8`) passed gofmt, `go test ./...`, Lexer/Parser 100.0% statement coverage and gate, Race, all three configured Fuzz targets, and Vet.
- [x] Confirmed the final workflow run and test job both completed successfully; no CI failures required correction.
- [x] Closed Increment 1447 after all gates passed on the final source revision.

## Constraints
- Direct development on `main`; no feature branches.
- Keep related tests in `parser/parser_test.go`; do not add test files.
- Incrementally update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.
- Hosted CI is the validation source; do not claim local test execution.
- CI failures do not block continuing development but must be diagnosed and fixed.

## Acceptance
- Both BOS payloads decode as the intended integer values.
- CRLF comments do not reorder or swallow adjacent ASCII dictionary pairs.
- Each BOS wrapper and subsequent ASCII token span matches the exact source position.
- All hosted CI gates pass on the final source commit.


- [x] Added `TestParseSourceMultipleBOSValuesAcrossCRLFCommentsPreservesOrder` to `parser/parser_test.go`.
- [x] Covered two BOS integer values in one nested ASCII dictionary, each followed by a CRLF comment and then another dictionary entry.
- [x] Asserted both decoded values, exact BOS wrapper spans, dictionary key order, and trailing `/tail 3` source positions.
- Source test commit: `00454758f273f95b0489a4a455f88944c868ffd8`; hosted CI validation pending.


## Validation closure
- CI #3640: https://github.com/jilieryuyi/go-PostScript/actions/runs/50619021833
- Final source commit: `00454758f273f95b0489a4a455f88944c868ffd8`.
- All required hosted checks passed; Increment 1447 is complete.
