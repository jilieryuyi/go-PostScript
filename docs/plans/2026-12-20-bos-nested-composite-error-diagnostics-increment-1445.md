# Increment 1445 — BOS-aware nested composite error diagnostics

Date: 2026-12-20
Branch: `main`

## Goal
Exercise public-source parser diagnostics when a valid BOS payload occurs inside still-open ASCII composite structures. Verify EOF and mismatched-closer errors point to the exact source position after the binary envelope, rather than confusing payload bytes with delimiters.

## Planned work
- [x] Confirm Increment 1444 CI #3636 (run `50618006234`) passed all gates on source SHA `327d4c479546b2e3a3d30a4d46b744dc195e8e85`.
- [x] Inspect existing nested composite EOF and mismatched-delimiter diagnostics tests; keep new cases in the existing parser test file.
- [x] Archive this plan before source changes.
- [ ] Add focused public `ParseSource` cases with a BOS payload inside nested array/procedure/dictionary structures, then trigger EOF and a mismatched closer.
- [ ] Assert SyntaxError messages and exact byte/line/column positions after the BOS payload.
- [x] Hosted CI #3637 (run `50618307992`, final source SHA `ae7a28caa32c35a19e7895274613352b0da7a382`) passed gofmt, `go test ./...`, Lexer/Parser 100.0% statement coverage and gate, Race, all three configured Fuzz targets, and Vet.
- [x] Confirmed the final workflow run and test job both completed successfully; no CI failures required correction.
- [x] Closed Increment 1445 after all gates passed on the final source revision.

## Constraints
- Direct development on `main`; no feature branches.
- Keep related tests in `parser/parser_test.go`; do not add test files.
- Incrementally update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.
- Hosted CI is the validation source; do not claim local test execution.
- CI failures do not block continuing development but must be diagnosed and fixed.

## Acceptance
- Valid BOS payload is parsed as one operand before the diagnostic condition.
- Unterminated composite and mismatched-closer errors point to the exact expected source location.
- All hosted CI gates pass on the final source commit.


- [x] Added `TestParseSourceBOSNestedCompositeDiagnosticsUsePostPayloadPositions` to `parser/parser_test.go`.
- [x] Added EOF-after-BOS and mismatched-closer-after-BOS cases; both assert exact byte/line/column diagnostics after the binary payload.
- Source test commit: `ae7a28caa32c35a19e7895274613352b0da7a382`; hosted CI validation pending.


## Validation closure
- CI #3637: https://github.com/jilieryuyi/go-PostScript/actions/runs/50618307992
- Final source commit: `ae7a28caa32c35a19e7895274613352b0da7a382`.
- All required hosted checks passed; Increment 1445 is complete.
