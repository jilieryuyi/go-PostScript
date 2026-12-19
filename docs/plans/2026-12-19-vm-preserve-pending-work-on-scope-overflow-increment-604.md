# Increment 604 — preserve pending execution work on control-scope scheduling overflow

- Date: 2026-12-19
- Branch: main
- Status: Implemented; CI queued; local validation unavailable
- Module: vm
- Scope: verify that Repeat, Loop, and Stopped scheduling failures do not disturb execution work already pending on the active execution stack.
- Test placement: add a focused table-driven regression test to the existing `vm/vm_test.go`; do not add a new test file.
- Expected behavior: when the active execution stack has one queued sentinel and insufficient free capacity for a control marker plus procedure body, the operator returns `ErrStackOverflow`; operand operands remain unchanged; the sentinel remains the only pending execution item.
- Acceptance criteria:
  - [x] Covered Repeat, Loop, and Stopped with the active execution stack deliberately one slot short.
  - [x] Asserted each operator returns `ErrStackOverflow` without consuming any operand.
  - [x] Asserted the pre-existing execution sentinel remains unchanged and in the same order.
  - [x] Asserted stack length and every occupied backing slot remain unchanged after failure.
  - [ ] Local `gofmt`, `go test ./vm`, and `go test ./...` were not executed through this GitHub connection; no test pass is claimed.
  - [x] CI run `50434143290` (Go CI) was queued at inspection; commit status pending with zero reported statuses. CI outcome will be recorded without blocking subsequent work.

- Test commit: `59a3d58828be13f64ec95f51be7d024fa5a9c1fc`.
