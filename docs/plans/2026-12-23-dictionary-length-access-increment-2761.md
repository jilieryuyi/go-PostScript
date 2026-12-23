# Increment 2761 — dictionary length operators enforce readable access

## Context

Dictionary `length` and `maxlength` expose public metadata, not dictionary entries. They are available for all four dictionary access modes; content lookup remains subject to ReadWrite/ReadOnly restrictions. Successful metadata reads must leave dictionary state unchanged.

## Scope

- Keep dictionary length metadata available in the dictionary branch of `arrayLength`, regardless of access mode.
- Keep dictionary capacity metadata available in `operatorMaxLength`, regardless of access mode.
- Add a VM regression matrix for ReadWrite, ReadOnly, ExecuteOnly, and NoAccess dictionaries.
- Verify successful result values and lower operand preservation for all four access modes; verify dictionary length/capacity/access state is unchanged.
- Keep tests in vm/vm_test.go and develop directly on main.

## Status

- [x] Increment 2760 full-suite validation confirmed by user feedback; no test rerun.
- [x] Audited arrayLength and operatorMaxLength; metadata is public and should remain available regardless of access mode.
- [x] Removed the incorrect readability gates: both operators now allow all four dictionary access modes.
- [x] Added TestDictionaryLengthMetadataAvailableAcrossAccessModes covering both operators and all four access modes.
- [x] No additional test file; production and test changes committed to main.
- Production commit: 6367bfa5539d7a0424f0569e4f914555248fe755.
- Test commit: 1b370449dc8b8385e5cb2ea1da60ef933d31af87.
- [x] Corrected the metadata-access semantics after user-reported regressions; content access checks remain enforced by dictionary Get/forall paths.
- [ ] Await user feedback for go test ./... -count=1 -v -timeout 300s; do not rerun tests already executed by the user.
- Completion: implementation and regression coverage corrected and committed; runtime validation pending (about 90%).

## Constraints

Ignore CI results. Do not rerun a full test suite already executed by the user. Update DEVELOPMENT_PLAN.md.
