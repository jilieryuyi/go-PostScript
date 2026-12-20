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
| 1368.4 | Execute focused Parser tests and inspect latest CI | [x] Complete |
| 1368.5 | Confirm normal/Race/Fuzz/coverage/Vet gates before marking complete | [x] Complete |

## CI

- Go CI #50593198339 for source commit `8d1333d` completed successfully.
- Confirmed successful steps: gofmt, `go test ./...`, Lexer and Parser
  statement coverage at 100.0%, `go test -race ./...`, all three Fuzz jobs,
  and `go vet ./...`.
- This closes runtime validation for the W-rooted active-cycle assertion.
  The later Increment 1370 test-only change has its own separate CI run.

## Test organization

No new test file. Parser regression remains consolidated in
`parser/parser_test.go`. No production parser code changed.
