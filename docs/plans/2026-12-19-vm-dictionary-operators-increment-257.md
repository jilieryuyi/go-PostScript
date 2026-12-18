# Increment 257 — complete core dictionary operators

## Goal
Close the PostScript VM's core dictionary operator gaps while preserving stack atomicity on errors.

## Findings
- The dictionary object already exposes Len, Capacity, Get, Put, and Delete with access checks.
- The VM currently registers dict/def/begin/end/currentdict/load/store/where, but does not register maxlength, known, or undef.
- VM length/get/put currently handle arrays and strings but omit dictionaries, despite dictionary methods being available.

## Scope
- Extend `length` to return dictionary entry count.
- Extend `get` and `put` to support dictionary keys/values using the dictionary object's validation and access checks.
- Add `maxlength`, `known`, and `undef` operators and register them.
- Preserve all operands when type, key, access, or capacity errors occur.
- Add tests to the existing `vm/vm_test.go`; do not create a new test file.

## Checklist
- [x] Inspect dictionary object API, VM operator registry, and existing tests.
- [x] Confirm missing dictionary operator coverage and implementation.
- [x] Extend `length` to report dictionary entry count.
- [x] Extend `get`/`put` to use dictionary keys and dictionary access enforcement.
- [x] Implement and register `maxlength`, `known`, and `undef`.
- [x] Add `TestDictionaryCoreOperatorsAndFailureAtomicity` to existing `vm/vm_test.go`.
- [x] Inspect Go CI run 50337272211 and Runner Diagnostic 50337272251; both failed with zero job steps, so no tests ran. Local gofmt/test execution is unavailable in this environment and is explicitly not reported as passed.
- [x] Update cumulative development records and finalize this plan.

## Validation
Do not claim tests passed unless they ran. CI failures do not block implementation.

## Status
Implementation and regression tests are committed. Go CI run 50337272211 and Runner Diagnostic 50337272251 both failed with zero job steps; no tests ran. Local gofmt/test execution is unavailable; no passing test claim is made.
