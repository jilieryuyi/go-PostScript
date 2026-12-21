# Increment 1707 — token / bytesavailable deferred-EOF lifecycle

## Goal
Verify that querying bytesavailable after token observes a deferred EOF without consuming or finalizing that EOF, so a later read still reports the close failure correctly.

## Scope
- Feed token a complete object and delimiter together with io.EOF.
- Verify token succeeds and the file remains open.
- Query bytesavailable; because EOF is already known and no pushed-back byte remains, expect -1.
- Verify bytesavailable is observational only: it must not close the file or consume the pending EOF transition.
- Execute read and assert the close error is propagated, the file becomes terminally closed, and the file operand remains unchanged.
- Keep regression coverage in vm/vm_test.go with existing token/bytesavailable/read tests.

## Acceptance
- [x] Add token → bytesavailable → read deferred-EOF lifecycle regression.
- [x] Assert bytesavailable returns -1 and does not close the file.
- [x] Assert subsequent read propagates close error and preserves its operand.
- [x] Reuse vm/vm_test.go; no new test source file.
- [ ] gofmt and focused tests pass.
- [ ] Full Go tests, race, configured fuzz, Vet, and Lexer/Parser acceptance pass.
- [ ] Hosted CI reconciled; fix any evidenced failures.

## Status
Regression committed; validation pending.
