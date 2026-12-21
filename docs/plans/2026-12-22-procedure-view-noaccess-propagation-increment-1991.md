# Increment 1991 — Procedure view noaccess propagation and monotonicity

## Audit
Procedure interval views produced by `getinterval` share the Procedure Identity access state. Restricting one view should affect the parent and all pre-existing sibling views. Access restrictions are monotonic and cannot be raised again.

## Regression coverage
- Apply `noaccess` to one interval view.
- Assert the parent alias and an already-created sibling view report NoAccess.
- Assert reads and scheduling/execution through the parent alias fail.
- Attempt `readonly` on the sibling view and assert failure preserves operand stack and shared NoAccess state.
- Keep all cases in `vm/vm_test.go`; no production change or new test file.

## Progress
- [x] Add noaccess propagation and alias behavior coverage.
- [x] Add monotonic access restriction failure assertions.
- [x] Update plan, status, and log.
- [ ] Local gofmt, focused/full tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Hosted CI terminal result for source SHA `ca0fbbb15a8383607d13febd0da867a02a4d475f`.

## Validation
No local Go validation was executed. Hosted CI result remains pending; no pass is claimed.
