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
- [x] Earlier full-suite validation was confirmed by user feedback.
- [x] Corrected the regression assertion after user-reported failures: compare dictionary-stack depth with its pre-execution baseline instead of assuming a fixed permanent depth of 3. Error unwinding restores the actual baseline (2 in this test context).
- [ ] Await user feedback for a fresh full-suite run after this test-only correction; do not rerun tests already executed by the user.
- Completion: implementation and assertion correction complete; post-fix runtime validation pending (about 90%).

## Constraints

Develop directly on `main`. Keep related VM tests together in `vm/vm_test.go`. Avoid unnecessary test files. Ignore all CI results.
