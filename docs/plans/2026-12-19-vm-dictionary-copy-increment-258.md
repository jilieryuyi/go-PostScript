# Increment 258 — dictionary copy semantics and atomicity

## Goal
Implement PostScript dictionary-to-dictionary `copy` and guarantee that capacity/access failures do not leave a partially copied destination.

## Findings
- VM `copy` currently supports operand-stack copies and array-to-array copies only.
- Dictionary exposes insertion-ordered snapshots and access/capacity metadata, but has no bulk-copy operation.
- Sequential calls to Put would risk partially mutating a destination if a later key exceeds capacity; preflight all source entries before changing destination state.

## Scope
- Add a dictionary-level copy operation that checks source readability, destination writability, and required destination capacity before mutation.
- Preserve destination entries not present in the source, while replacing matching keys and adding missing source keys.
- Extend VM `copy` to accept a dictionary source and dictionary destination, returning the destination dictionary.
- Add tests in existing `object/dictionary_test.go` if present; otherwise consolidate tests in existing `vm/vm_test.go`. Do not create a new test file.
- Cover success, self-copy, readonly/noaccess source/destination, insufficient capacity atomicity, and wrong operand types.

## Checklist
- [x] Inspect current copy operator, dictionary access API, and existing tests.
- [x] Confirm dictionary-to-dictionary copy is missing.
- [x] Add `(*Dictionary).CopyFrom` with source-readability, destination-writability, and capacity preflight checks before mutation.
- [x] Extend VM `copy` to accept dictionary source/destination and return the destination dictionary.
- [x] Add object-level tests in existing `object/object_test.go` and VM operator tests in existing `vm/vm_test.go`; no new test files.
- [x] Inspect Go CI run 50337901756 and Runner Diagnostic 50337901826; both failed with zero job steps, so tests did not run. Local gofmt/Go test execution is unavailable in this environment; no passing test claim is made.
- [x] Update cumulative development records and finalize this plan.

## Validation
No test success claims without execution. CI runner failures do not block implementation.

## Status
Implementation and regression tests committed; Go CI run 50337901756 and Runner Diagnostic 50337901826 both failed with zero job steps. Tests did not execute; local gofmt/Go test execution is unavailable. No passing test claim is made.
