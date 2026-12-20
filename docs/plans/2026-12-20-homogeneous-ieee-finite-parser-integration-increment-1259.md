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
- [x] Added `TestParseHomogeneousIEEE754FiniteSourceToAST` to the existing `parser/parser_test.go`; no new test file.
- [x] Added assertions for signed zero, positive/negative minimum subnormals, positive/negative maximum finite values, AST Real type/value bit patterns, and trailing-token source offsets.
- [ ] Run gofmt, focused Parser tests, full test suite, coverage, race, fuzz, and vet in CI.
- [ ] Record the exact CI job status and diagnostics; queued/cancelled runs are not passes.
- [ ] Update plan/status/log with commit IDs and validation evidence.

## CI baseline
- Go CI #3390 (run ID `50563416929`) remained queued for hours with zero steps. The new source commit `ce81c9aad642d7d5915a5bf130dce6ae23f7c65d` triggered CI #3391 (run ID `50563888513`), which is the current validation run.
- Its sole `test` job remains queued with no steps executed as of plan creation.
- Workflow concurrency group is `go-postscript-ci-v2-${{ github.ref }}` with `cancel-in-progress: true`; avoid another Go-source push until #3390 starts or finishes.
- Documentation-only changes do not match the workflow's push path filters (`**.go`, `go.mod`, `go.sum`, `.github/workflows/**`), so plan/status/log updates will not trigger or supersede the Go CI run.

## Test organization
Use the existing `parser/parser_test.go`. Keep Lexer coverage in `lexer/lexer_test.go`; do not add one-file-per-case tests.

## Status
Source/test implementation committed in `ce81c9aad642d7d5915a5bf130dce6ae23f7c65d`; CI #3391 is queued and validation remains pending. No test result is claimed.

## CI queue follow-up — 2026-12-20
- Rechecked run #3391 (ID `50563888513`): workflow and its `test` job remain `queued`; job has no execution steps and no logs URL. The run targets source SHA `ce81c9aad642d7d5915a5bf130dce6ae23f7c65d`.
- Earlier run #3390 is now `cancelled`, consistent with the workflow's same-ref `concurrency.cancel-in-progress: true` policy after #3391 was created. This is not a test failure or pass.
- Workflow file exposes `workflow_dispatch`, but the connected GitHub actions do not provide a workflow-dispatch operation; do not claim manual dispatch was attempted or succeeded.
- The GitHub connection supports repository reads and file commits, but does not provide a supported self-service action to assign a hosted runner to the queued job. Avoid repeated source pushes: each new push cancels the prior same-ref run without proving runner recovery.
- Next validation action: keep monitoring #3391; if it starts, inspect all steps and fix any failures. If it remains queued with no steps, escalate the run ID to GitHub Support / use repository-owner Actions UI to investigate runner allocation, rather than manufacturing further commits.

