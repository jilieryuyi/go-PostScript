# Increment 2760 — dictionary operators reject unreadable string keys atomically

## Context

VM dictionary operators accept runtime PostScript strings as dictionary keys by normalizing readable string contents into literal-name keys. ExecuteOnly and NoAccess strings must not be inspected as keys. This permission failure must happen before any operand consumption or dictionary mutation.

## Scope

- Add regression coverage to the existing vm/vm_test.go.
- Cover load, where, store, get, known, put, and undef with ExecuteOnly and NoAccess string keys.
- Verify every rejected operation preserves the complete operand stack, dictionary entries, and dictionary access mode.
- Exercise dictionary-stack lookup operators and explicit-dictionary operators.
- Change production code only if the new regression test reveals a defect.

## Status

- [x] Increment 2759 full-suite validation confirmed by user feedback; no test rerun.
- [x] Audited normalizeRuntimeDictionaryKey and all seven dictionary-key operator paths; each normalizes the runtime string before lookup or mutation.
- [x] Added TestDictionaryOperatorsRejectUnreadableStringKeysAtomically for both ExecuteOnly and NoAccess keys across all seven operators.
- [x] Reused vm/vm_test.go; no production changes and no new test file.
- Test commit: 70d221f3fc1f44a782c6ac8c84e616ef4ae5e225.
- [ ] Await user feedback for go test ./... -count=1 -v -timeout 300s; do not rerun tests already executed by the user.
- Completion: regression implementation and static review complete; runtime validation pending (about 90%).

## Constraints

Develop directly on main. Keep related VM tests in vm/vm_test.go. Update DEVELOPMENT_PLAN.md. Ignore CI results.
