# Increment 604 — preserve pending execution work on control-scope scheduling overflow

- Date: 2026-12-19
- Branch: main
- Status: Planned; implementation pending
- Module: vm
- Scope: verify that Repeat, Loop, and Stopped scheduling failures do not disturb execution work already pending on the active execution stack.
- Test placement: add a focused table-driven regression test to the existing `vm/vm_test.go`; do not add a new test file.
- Expected behavior: when the active execution stack has one queued sentinel and insufficient free capacity for a control marker plus procedure body, the operator returns `ErrStackOverflow`; operand operands remain unchanged; the sentinel remains the only pending execution item.
- Acceptance criteria:
  - [ ] Cover Repeat, Loop, and Stopped with the active execution stack deliberately one slot short.
  - [ ] Assert each operator returns `ErrStackOverflow` without consuming any operand.
  - [ ] Assert the pre-existing execution sentinel remains unchanged and in the same order.
  - [ ] Assert stack length and every occupied backing slot remain unchanged after failure.
  - [ ] Run formatting and Go tests where possible; report unavailable validation honestly.
  - [ ] Record CI result independently; CI failure does not block subsequent work.
