# Increment 1368 — Correct W-rooted active-cycle closure

Date: 2026-12-20
Branch: `main`
Source commit: `8d1333dc9f5450f3dd0a7e11377b4008fdcfa06c`

## Finding

A second static graph review found the Increment 1367 assertion still modeled
the active-path semantics incorrectly. When traversal starts at W, the active
path is W -> X -> Z. Z's only child references W, which is already active.
Therefore the cycle closure is the direct child of Z:

`W -> X -> Z -> empty-closure(W)`

The W node must not be expanded again, and the traversal must not continue
through W -> X. The previous nested W -> X expectation was incorrect.

## Plan and status

| Item | Work | Status |
|---|---|---|
| 1368.1 | Re-evaluate object table and active-path semantics from W root | [x] Complete |
| 1368.2 | Correct `assertFromW` to assert Z's child is the empty closure | [x] Complete |
| 1368.3 | Keep regression in existing `parser/parser_test.go` | [x] Complete |
| 1368.4 | Execute focused Parser tests and inspect latest CI | [ ] Pending |
| 1368.5 | Confirm normal/Race/Fuzz/coverage/Vet gates before marking complete | [ ] Pending |

## CI

- Previous Go CI #50593050968 was still queued at last inspection; no result
  or test pass is claimed.
- A new run is expected for this source commit; inspect its status and logs.
- No local test result is claimed.

## Test organization

No new test file. Parser regression remains consolidated in
`parser/parser_test.go`. No production parser code changed.
