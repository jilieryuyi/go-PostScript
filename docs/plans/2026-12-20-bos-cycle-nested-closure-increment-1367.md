# Increment 1367 — Correct nested W-rooted cycle closure

Date: 2026-12-20
Branch: `main`
Previous source commit: `3f835d465b4d2554d025c510df02049d4f6c154b`
Correction commits: `e628208509e5b5deda602821a198500cdf96734e`, `ec7b99458a5b6405c89f40ebe62d21277e1d33a5`

## Finding

CI #50591252299 fails in normal and Race tests at the W-rooted case of
`FuzzBinaryObjectNodeSharedNodeDualCycleRetryParity`.

The actual object graph is:

`W -> X -> Z -> W -> X`

When traversal starts at W, both W and X are active by the time X's Z child
is expanded. Z and its W child are still materialized; the W child's X edge
is the empty cycle-closure node. The previous Increment 1366 assertion
incorrectly expected the W node itself to be the empty closure.

This is a test-shape correction only. No production parser semantics change.

## Plan and status

| Item | Work | Status |
|---|---|---|
| 1367.1 | Retrieve normal/Race CI logs and inspect exact failing AST | [x] Complete |
| 1367.2 | Correct `assertFromW` to assert Z -> W -> empty active-X closure | [x] Complete |
| 1367.3 | Clarify cycle-path comments and failure labels | [x] Complete |
| 1367.4 | Keep the regression in existing `parser/parser_test.go` | [x] Complete |
| 1367.5 | Run focused Parser tests and full CI; inspect all gates | [ ] Pending |
| 1367.6 | Update archive/status/coverage only from observed results | [ ] Pending |

## Test organization and validation

- No new test file or top-level test function.
- Preserve all Parser tests in `parser/parser_test.go`.
- Do not claim local tests passed; validation is pending GitHub Actions.
- Lexer/Parser 100% statement coverage from CI #50591252299 remains confirmed,
  but does not imply the full test suite passed.
- Prior CI: Go CI #50591252299 failed only at this W-rooted AST assertion in
  normal and Race test runs; all three fuzz jobs, gofmt, coverage gates, and
  `go vet ./...` passed.


## CI tracking update

- Source correction commit: `ec7b99458a5b6405c89f40ebe62d21277e1d33a5`.
- Go CI run #50593050968 / job #156111060739 was created for the corrected source commit and is currently queued.
- The earlier run #50593029906 for the intermediate correction commit was cancelled by the subsequent push.
- Local clone/test execution is unavailable in this environment because GitHub DNS/network access failed; no local test result is claimed.
- [ ] Await #50593050968, inspect normal/Race logs and confirm all workflow gates.
