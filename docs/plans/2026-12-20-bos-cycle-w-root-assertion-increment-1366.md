# Increment 1366 — Correct W-rooted BOS cycle assertion

Date: 2026-12-20
Branch: `main`
CI evidence: #50590992192 / job #156104680864 (completed failure)

## Confirmed failure
Parser normal and Race suites now fail only in `FuzzBinaryObjectNodeSharedNodeDualCycleRetryParity` at the W-rooted retry assertion:
- Traversal begins at W -> X.
- X's Y child expands to Y -> X, which closes at the active X.
- X's Z child points to W, which is already the active root; it must close immediately as an empty array node.
- Existing `assertFromW` incorrectly delegates to `assertFullX`, which expects Z -> W -> X expansion. That expectation is only valid when W is not already active.

The Z-rooted depth boundary correction from Increment 1365 is effective; the remaining error is a stale W-rooted cycle-shape assertion.

Other CI:
- Format, Lexer/Parser 100% statement coverage, all three fuzz jobs, and `go vet ./...` passed.
- VM and object packages passed standard and Race tests.

## Plan

| Item | Work | Status |
|---|---|---|
| 1366.1 | Retrieve and inspect CI #50590992192 diagnostics | [x] Complete |
| 1366.2 | Replace W-rooted assertion with path-aware X/Y/Z/scalar shape checks | [ ] Pending |
| 1366.3 | Preserve W-rooted maxDepth boundary (fail 3, pass 4) | [ ] Pending |
| 1366.4 | Commit in existing parser/parser_test.go on main | [ ] Pending |
| 1366.5 | Re-run normal/Race, coverage, fuzz, vet and inspect CI | [ ] Pending |

## Guardrails
- Only `main`; no new test file.
- Keep Parser tests in `parser/parser_test.go`.
- Do not modify production parser cycle semantics for a test-only shape mismatch.
- Do not claim CI green until full workflow success.
