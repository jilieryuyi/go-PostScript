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
- [ ] Implement `normalizeDiagnosticPosition` to clamp only negative byte offsets to zero; preserve line/column coordinates and error messages.
- [ ] Apply normalization consistently to positions emitted by token-stream preflight validation, including EOF source-span errors.
- [ ] Keep parser regressions in existing `parser/parser_test.go`; do not add a new test file.
- [ ] Run focused validation-helper tests, full parser tests, full repository tests, Race, Parser/Lexer coverage, Fuzz, and Vet.
- [ ] Update plan/status with exact CI results; do not mark validation complete while CI is queued.

## Dependencies
- Increment 1271 BOS corrective CI #3419 (run `50570377720`) is queued. This increment is planned only; do not start parser source edits until the BOS CI result is available, to keep diagnosis and CI runs attributable.

## Validation
- CI #3410 log reports negative source-span diagnostics at parser test lines 35323 and 37573 with actual offset -1 where tests expect offset 0.
- Static source inspection found the orphaned helper comment but no implementation.
- No local Go test execution claimed.
