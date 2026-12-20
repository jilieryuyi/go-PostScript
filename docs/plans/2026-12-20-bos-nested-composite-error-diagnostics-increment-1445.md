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
- [ ] Validate gofmt, `go test ./...`, Lexer/Parser 100% statement coverage and gate, Race, all configured Fuzz targets, and Vet in hosted CI.
- [ ] Record/correct any CI failures and close only after all gates pass on the final source revision.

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
