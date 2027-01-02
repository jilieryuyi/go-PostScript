# Increment 331 — Dictionary access permissions with canonical key aliases

## Goal
Verify that canonical string/name and integer/real key identity does not bypass dictionary access restrictions, and that failed accesses remain atomic through object and VM APIs.

## Audit
- Dictionary.Get checks readability before key lookup; ExecuteOnly and NoAccess deny reads.
- Dictionary.Put and Delete require ReadWrite.
- CopyFrom requires a writable destination and a readable source (ReadWrite or ReadOnly).
- Existing VM access tests cover representative permissions with literal-name keys, but not equivalent aliases or the source/destination CopyFrom permission matrix.
- DictionaryStack.Lookup/Find must propagate a denied top-scope read instead of silently falling through to a lower scope.

## Scope
- Add object-layer tests in existing object/object_test.go for alias-based Get/Put/Delete permission behavior and CopyFrom source/destination permission behavior.
- Add VM tests in existing vm/vm_test.go for aliases through get/known/undef/load/where/store and for a denied inner-scope read not falling through to an outer alias.
- Keep tests grouped in existing module test files; no new test files.
- Modify production code only if regression tests expose an actual inconsistency.

## Checklist
- [x] Audit Dictionary access checks and existing VM permission tests.
- [x] Add object-level alias permission and CopyFrom source/destination access matrix tests in existing object/object_test.go.
- [x] Add VM alias access and denied-inner-scope regression tests in existing vm/vm_test.go.
- [ ] Run gofmt, focused tests, and go test ./...; not executed, validation remains unverified.
- [x] Update plan, DEVELOPMENT_STATUS.md, and DEVELOPMENT_LOG.md.
- [x] Inspect CI runs; both object and VM test commits triggered Go CI and Runner Diagnostic failures whose jobs returned no steps/logs.

## Validation
- Aliased keys cannot read ExecuteOnly/NoAccess dictionaries.
- Aliased keys cannot mutate ReadOnly/ExecuteOnly/NoAccess dictionaries.
- CopyFrom permits ReadOnly sources and rejects ExecuteOnly/NoAccess sources; restricted destinations remain unchanged.
- A denied read in the top dictionary scope returns an error and does not reveal a lower-scope value.
- All failed VM operations preserve operands and dictionary entries.
