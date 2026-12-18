# Increment 514 — Final-operator stack-integrity rollback ordering

## Goal
Fix and test the Execute deferred-cleanup boundary where the final operator replaces a core context stack pointer and mutates the original dictionary stack, causing a synthesized integrity error only during deferred cleanup.

## Checklist
- [x] Inspect Execute's deferred cleanup and existing stack-pointer/rollback tests.
- [x] Reproduce the terminal-operator path where integrity failure is discovered only in defer.
- [ ] Ensure synthesized stack-integrity errors are established before deciding whether dictionary-stack rollback is required.
- [ ] Preserve the original operand/dictionary/execution stack pointers and restore dictionary-stack entries on the failure path.
- [ ] Verify the permanent dictionary base and subsequent Interpreter reuse.
- [ ] Add one focused regression test in vm/vm_test.go; do not scatter test files.
- [ ] Run gofmt and focused/full Go tests.

## Contract
Any Execute call that returns an error, including an error synthesized during deferred integrity checks, restores the dictionary-stack entry snapshot and original stack pointers. Completed operand effects are not transactional and remain as-is.

## Validation policy
Do not claim tests passed unless commands execute. CI failures do not block the next increment; report observed workflow metadata and missing logs accurately.
