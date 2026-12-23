# Increment 2761 — dictionary length operators enforce readable access

## Context

Dictionary `length` and `maxlength` expose dictionary metadata. Under the VM access model, metadata reads must respect dictionary readability: ReadWrite and ReadOnly dictionaries are readable, while ExecuteOnly and NoAccess dictionaries are not. A rejected read must leave the operand stack and dictionary state unchanged.

## Scope

- Enforce readable access in the dictionary branch of `arrayLength`, used by the `length` operator.
- Enforce readable access in `operatorMaxLength`.
- Add a VM regression matrix for ReadWrite, ReadOnly, ExecuteOnly, and NoAccess dictionaries.
- Verify successful result values and lower operand preservation; verify rejected operations preserve all operands and dictionary length/capacity/access state.
- Keep tests in vm/vm_test.go and develop directly on main.

## Status

- [x] Increment 2760 full-suite validation confirmed by user feedback; no test rerun.
- [x] Audited arrayLength and operatorMaxLength; both previously exposed dictionary metadata without checking access mode.
- [x] Updated both operator paths to reject ExecuteOnly and NoAccess dictionaries while allowing ReadWrite and ReadOnly.
- [x] Added TestDictionaryLengthOperatorsRequireReadableAccessAtomically covering both operators and all four access modes.
- [x] No additional test file; production and test changes committed to main.
- Production commit: 6367bfa5539d7a0424f0569e4f914555248fe755.
- Test commit: 1b370449dc8b8385e5cb2ea1da60ef933d31af87.
- [ ] Await user feedback for go test ./... -count=1 -v -timeout 300s; do not rerun tests already executed by the user.
- Completion: implementation and regression coverage committed; runtime validation pending (about 90%).

## Constraints

Ignore CI results. Do not rerun a full test suite already executed by the user. Update DEVELOPMENT_PLAN.md.
