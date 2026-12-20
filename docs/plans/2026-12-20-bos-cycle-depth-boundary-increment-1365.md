# Increment 1365 — Correct Z-rooted BOS cycle depth boundary

Date: 2026-12-20
Branch: `main`
CI evidence: #50590497335 / job #156103194211 (completed failure)

## Confirmed failure
The normal test suite and Race Detector both fail in `FuzzBinaryObjectNodeSharedNodeDualCycleRetryParity`:
- Z-rooted traversal retry at maxDepth=4 fails at the active-X cycle-closing edge.
- Graph path is Z -> W -> X -> Y -> X. The final cycle-closing X is still materialized as an array node and is subject to the composite-depth guard.
- Therefore the correct minimum successful maxDepth for Z-rooted traversal is 5, while depth 3 remains a valid failure boundary.

Other CI results:
- Go formatting passed.
- Lexer and Parser statement coverage gates passed at 100.0%.
- Lexer Fuzz, Parser source Fuzz, Parser arbitrary-token-stream Fuzz passed.
- `go vet ./...` passed.
- VM and object package tests passed; Parser ordinary/Race fail only at this stale Z-rooted depth expectation.

## Plan

| Item | Work | Status |
|---|---|---|
| 1365.1 | Retrieve and inspect CI diagnostics for #50590497335 | [x] Complete |
| 1365.2 | Correct Z-rooted retry minimum depth from 4 to 5 | [x] Complete |
| 1365.3 | Correct alternate Z-rooted traversal depth from 4 to 5 | [x] Complete |
| 1365.4 | Keep the change in existing parser/parser_test.go and commit on main | [x] Complete — a6bb3f6 |
| 1365.5 | Re-run CI; confirm Parser normal/Race, coverage, fuzz, vet | [ ] Pending |

## Guardrails
- Only `main`.
- Keep Parser tests together in `parser/parser_test.go`.
- No new test file.
- Do not change production depth/cycle behavior; the CI failure is a stale test boundary.
- Do not claim success until the next CI run finishes.


## Progress update
- [x] Updated Z-rooted retry boundary from maxDepth 4 to 5; depth 3 remains the failing boundary.
- [x] Updated alternate Z-rooted traversal depth to 5.
- [x] Existing `parser/parser_test.go` only; no new test file.
- [x] Commit: `a6bb3f6c498d34287de4de3e7950937434519c29`.
- [x] CI #50590992192 detected; queued at last check.
- [ ] Inspect next full CI result.


## Follow-up
- The Z-rooted depth boundary change is implemented, but CI #50590992192 exposed a separate W-rooted cycle-shape assertion mismatch. Full CI closure is tracked by Increment 1366.
