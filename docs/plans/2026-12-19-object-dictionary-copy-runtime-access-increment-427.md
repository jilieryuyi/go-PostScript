# Increment 427 — Dictionary CopyFrom runtime object access preservation

## Goal
Verify that shallow CopyFrom preserves the identity and access restrictions of mutable runtime Array and String objects stored in Object.Value.

## Audit
- Increment 426 verifies pointer identity and shared mutation for runtime *Array and *String payloads.
- object/composite.go defines four monotonic access modes: ReadWrite, ReadOnly, ExecuteOnly, and NoAccess.
- Array and String expose distinct read, write, and execute APIs; no CopyFrom test previously covered the full access-mode matrix.

## Changes
- Add TestDictionaryCopyFromPreservesRuntimeObjectAccess to object/object_test.go.
- Exercise all four access modes for both Array and String values.
- Verify exact pointer identity and unchanged access mode after CopyFrom.
- Verify Get/Put and ExecutableValues/ExecutableBytes continue to enforce the expected permissions.
- Confirm source dictionary references remain unchanged.
- No production code changes and no new test files.

## Checklist
- [x] Inspect Array/String access model and existing CopyFrom identity coverage.
- [x] Add table-driven coverage for ReadWrite, ReadOnly, ExecuteOnly, and NoAccess.
- [x] Verify copied Array and String pointer identity and access mode.
- [x] Verify read/write/execute operations obey the original access restrictions.
- [x] Keep related tests centralized in object/object_test.go.
- [x] Update cumulative plan, status, log, and this increment archive.
- [ ] Run gofmt, focused object tests, and go test ./...; execution unverified.

## Validation targets
- CopyFrom does not clone or relax runtime object permissions.
- ReadWrite permits read/write/execute; ReadOnly permits read only; ExecuteOnly permits execute only; NoAccess permits none.
- Source and destination retain references to the same runtime objects.
- Test execution remains unverified until a runner provides usable logs.
