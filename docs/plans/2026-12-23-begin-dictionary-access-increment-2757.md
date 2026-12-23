# Increment 2757 — begin rejects unreadable dictionaries atomically

## Context

Dictionary `forall` and `begin` both require readable dictionaries. The implementation already checks access before mutating stacks, but the `begin` behavior lacked a focused regression assertion that a rejected invocation preserves both operand and dictionary stacks.

## Scope

- Keep dictionary access regression tests together in `vm/vm_test.go`.
- Cover execute-only and no-access dictionaries passed to `begin`.
- Verify the expected access error, preservation of the dictionary operand, and unchanged permanent dictionary-stack depth.
- Change production code only if the regression exposes a defect.
- Do not create a new test file.

## Status

- [x] Increment 2756 full-suite validation recorded from user feedback; no test rerun.
- [x] Audited `operatorBegin`: readability is checked before pushing to the dictionary stack or consuming the operand.
- [x] Added `TestBeginRejectsUnreadableDictionaryWithoutConsumingOperand` to `vm/vm_test.go`, covering `ExecuteOnly` and `NoAccess`.
- [x] No production defect identified; no production changes needed.
- [ ] Await user feedback for `go test ./... -count=1 -v -timeout 300s`; do not rerun a test the user has already executed.
- Completion: implementation and static review complete; runtime validation pending (about 90%).

## Constraints

Develop directly on `main`. Keep related VM tests together in `vm/vm_test.go`. Avoid unnecessary test files. Ignore all CI results.
