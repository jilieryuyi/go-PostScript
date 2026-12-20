# Increment 1272 — Parser diagnostic position normalization

Date: 2026-12-20
Branch: `main`

## Evidence
- CI #3410 parser tests fail for negative source spans because `SyntaxError.Position.Offset` leaks a negative byte offset.
- `parser/parser.go` contains an orphaned comment describing `normalizeDiagnosticPosition`, but no such function exists.
- `TestParserValidationHelperContracts/token_stream_preflight` expects negative offsets to be clamped to zero while preserving the original diagnostic message.
- Related failures also include parser preflight/runtime cursor semantics and BOS graph traversal; these are explicitly out of scope for this increment.

## Tasks
- [x] Archive this plan before source changes.
- [x] Implemented `normalizeDiagnosticPosition` to clamp only negative byte offsets to zero; preserve line/column coordinates and error messages (`c75282c`).
- [x] Applied normalization consistently to token-stream preflight positions, including EOF source-span errors.
- [x] Added helper regressions to existing `parser/parser_test.go`; no new test file.
- [ ] CI #3420 (run `50570567969`) failed before tests due repository compile/format blockers in VM and Lexer; fixed in `5f92e44`. CI #3421 (run `50570693999`) is queued to validate both increments. No pass is claimed.
- [ ] Update plan/status with exact CI results; do not mark validation complete while CI is queued.

## Dependencies and current validation
- CI #3419 (run `50570377720`) remained queued and was superseded by combined run #3420 (run `50570567969`) after parser source work was included.
- CI #3420 failed before tests because of the malformed VM `operatorStore` block and an unused Lexer local. Both build blockers were fixed in `5f92e44`.
- CI #3421 (run `50570693999`, commit `5f92e44`) is queued to validate both Increment 1271 and 1272. No pass is claimed.

## Validation
- CI #3410 log reports negative source-span diagnostics at parser test lines 35323 and 37573 with actual offset -1 where tests expect offset 0.
- Static source inspection found the orphaned helper comment but no implementation.
- No local Go test execution claimed.
