# Increment 332 — Dictionary copy self-identity and mixed-scope failure semantics

## Goal
Lock down no-op copy permission semantics, monotonic access tightening, and the interaction of nested dictionary permissions with store/load/where and capacity failures.

## Audit findings
- Dictionary.CopyFrom checks destination write access and source read access before the self-copy identity check. Thus only a ReadWrite self-copy is a successful no-op; ReadOnly, ExecuteOnly, and NoAccess self-copy calls are rejected as writes.
- DictionaryStack.Lookup/Find searches from inner to outer and propagates the first dictionary access error. It does not silently fall through after a denied read.
- operatorStore calls Find before Put, so a readable ReadOnly shadow blocks mutation instead of updating an outer writable binding. Missing names are defined in the current dictionary and Put enforces both key validity and capacity.
- CopyFrom validates all source keys and constructs a detached candidate before its final capacity check; the destination remains unchanged on either validation or capacity failure.

## Scope
- Add object tests to existing object/object_test.go for self-copy under all access modes, monotonic tightening followed by denied operations, and malformed-source-vs-capacity failure precedence/atomicity.
- Add VM tests to existing vm/vm_test.go for ReadOnly/ReadWrite mixed nested scopes, alias-aware load/where/store behavior, and store capacity/key-validation failures preserving operands and dictionaries.
- No new test files; production changes only if a test demonstrates an actual defect.

## Checklist
- [x] Audit CopyFrom, DictionaryStack.Lookup/Find, operatorStore, and existing capacity/shadowing tests.
- [x] Add object CopyFrom self-copy/access tightening and capacity-preflight tests in existing object/object_test.go.
- [x] Add VM mixed-scope and store failure atomicity tests in existing vm/vm_test.go.
- [ ] Run gofmt, focused tests, and go test ./...; not executed because the local clone failed DNS resolution.
- [ ] Update plan, DEVELOPMENT_STATUS.md, and DEVELOPMENT_LOG.md.
- [x] Inspect CI runs; both test commits triggered Go CI and Runner Diagnostic failures with no job steps/logs.

## Validation targets
- Self-copy remains a no-op only when destination write and source read permissions both permit it; denied calls preserve state.
- Access restrictions only become stricter; previously stored entries remain unchanged after denied reads/writes.
- ReadOnly inner scopes permit load/where but prevent store from mutating an outer writable alias.
- Missing-key store uses current scope and preserves operands/state when capacity or key validation fails.
- CopyFrom validation errors take precedence over final capacity overflow when the source contains a malformed key, and neither failure mutates destination.
