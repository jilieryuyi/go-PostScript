# Increment 1444 — BOS payloads across nested ASCII dictionaries

Date: 2026-12-20
Branch: `main`

## Goal
Extend public `ParseSource` integration coverage for BOS operands embedded across multiple nested ASCII dictionary/array boundaries. Verify dictionary key/value pairing, composite order, binary source spans, and continued parsing of ASCII dictionary entries after BOS payloads.

## Planned work
- [x] Confirm Increment 1443 CI #3635 (run `50617715507`) passed all gates on source SHA `06166a187774d1fe69d30f204e7d0a25cf029e37`.
- [x] Inspect existing BOS dictionary key/value test and AST dictionary conventions; reuse the existing BOS source helpers.
- [x] Archive this plan before source changes.
- [ ] Add one focused test in `parser/parser_test.go` with an outer ASCII dictionary containing an array, an inner ASCII dictionary with a BOS array value, and a second nested ASCII dictionary following the BOS payload.
- [ ] Assert dictionary key/value pairing at each level, exact BOS wrapper offsets, decoded numeric value, and source order of ASCII siblings before and after the payload.
- [ ] Validate gofmt, `go test ./...`, Lexer/Parser 100% statement coverage and gate, Race, all configured Fuzz targets, and Vet in hosted CI.
- [ ] Record/correct any CI failures and close only after all gates pass on the final source revision.

## Constraints
- Direct development on `main`; no feature branches.
- Keep related tests in `parser/parser_test.go`; do not add test files.
- Incrementally update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.
- Hosted CI is the validation source; do not claim local test execution.
- CI failures do not block continuing development but must be diagnosed and fixed.

## Acceptance
- Public `ParseSource` parses nested ASCII dictionaries and arrays containing BOS data.
- AST retains key/value pairs and composite nesting in source order.
- BOS decoded value and exact byte span are verified.
- ASCII dictionary entries surrounding the BOS payload are present with expected values.
- All hosted CI gates pass on the final source commit.


- [x] Added `TestParseSourceBOSAcrossNestedASCIIDictionariesPreservesPairOrder` to `parser/parser_test.go`.
- [x] Covered an outer ASCII dictionary/array, an inner dictionary with a BOS real-array value, and a nested ASCII dictionary following the payload.
- [x] Asserted dictionary key/value pairing, exact BOS wrapper offsets, decoded 2.5 value, and ASCII entries before and after the binary payload at nested levels.
- Source test commit: `327d4c479546b2e3a3d30a4d46b744dc195e8e85`; hosted CI validation pending.
