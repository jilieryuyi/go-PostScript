# Increment 1259 — Homogeneous IEEE/native finite-real Parser integration

Date: 2026-12-20
Branch: `main`

## Objective
Complete the positive-path source-to-AST coverage for homogeneous IEEE-754/native-real arrays. Existing Parser integration tests reject NaN and both infinities across all four encodings, while the positive finite path is not represented by a dedicated end-to-end matrix. Lexer tests already cover the encoding and raw-bit decoding matrix.

## Scope
- Extend `parser/parser_test.go` with one consolidated source-to-AST test adjacent to `TestParseHomogeneousIEEE754NonFiniteSourceToAST`.
- Cover representation bytes 48, 49, 176, and 177.
- Cover finite positive/negative values, positive/negative zero, subnormal values, and largest finite binary32 values where representation permits.
- Assert token/AST type, exact float32-to-float64 value, sign bit for zero, and preserved following token after opaque payload.
- Keep NaN/infinity rejection tests unchanged.
- No new test file; no production changes unless a reproducible Parser defect is found.

## Ordered tasks
- [x] Archive this plan before source changes.
- [x] Inspect Lexer representation mapping and existing exhaustive Lexer tests.
- [x] Confirm Parser currently has end-to-end exceptional-value rejection for all four encodings.
- [ ] Add positive finite source-to-AST cases to the existing `parser/parser_test.go`.
- [ ] Verify signed zero, subnormal values, maximum finite values, and next-token offsets.
- [ ] Run gofmt, focused Parser tests, full test suite, coverage, race, fuzz, and vet in CI.
- [ ] Record the exact CI job status and diagnostics; queued/cancelled runs are not passes.
- [ ] Update plan/status/log with commit IDs and validation evidence.

## CI baseline
- Go CI #3390 (run ID `50563416929`) validates source commit `4c06520cf5a0ffc7e5248261f0ee4ccb034c9cef`.
- Its sole `test` job remains queued with no steps executed as of plan creation.
- Workflow concurrency group is `go-postscript-ci-v2-${{ github.ref }}` with `cancel-in-progress: true`; avoid another Go-source push until #3390 starts or finishes.
- Documentation-only changes do not match the workflow's push path filters (`**.go`, `go.mod`, `go.sum`, `.github/workflows/**`), so plan/status/log updates will not trigger or supersede the Go CI run.

## Test organization
Use the existing `parser/parser_test.go`. Keep Lexer coverage in `lexer/lexer_test.go`; do not add one-file-per-case tests.

## Status
Plan archived; source/test implementation pending. No test result is claimed.
