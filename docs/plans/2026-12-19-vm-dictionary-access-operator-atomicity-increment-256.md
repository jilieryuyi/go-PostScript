# Increment 256 — dictionary access operator atomicity

## Goal
Strengthen VM regression coverage for PostScript dictionary access restrictions at the operator boundary, including operand-stack preservation on rejected writes and reads.

## Findings
- Dictionary objects already enforce ReadWrite/ReadOnly/ExecuteOnly/NoAccess in their core Get/Put methods.
- Existing tests verify that access operators change composite access modes and that some array/string mutation failures preserve operands.
- The existing VM tests do not directly verify that `def` and `store` reject writes to a readonly dictionary without consuming their operands, nor that `load`/ `where` preserve their key operand when an execute-only/no-access dictionary blocks lookup.

## Scope
- Add a focused table-driven regression test to existing `vm/vm_test.go`.
- Verify readonly dictionary writes via `def` and `store` preserve operand stack contents and dictionary contents.
- Verify executeonly/noaccess dictionary lookups via `load` and `where` return access errors without consuming their key operand.
- No new test file and no production changes unless a concrete behavior defect is exposed.

## Checklist
- [x] Inspect dictionary access enforcement and existing access/operator tests.
- [x] Identify missing operator-boundary coverage for dictionary access failures.
- [x] Add `TestDictionaryAccessFailuresPreserveOperatorOperands` to the existing `vm/vm_test.go`.
- [x] Cover readonly `def`/`store` failures, unchanged operands, and unchanged dictionary contents.
- [x] Cover executeonly/noaccess `load`/`where` failures and preservation of the lookup key.
- [x] Inspect Go 1.22 module compatibility and existing test imports; required `fmt` and `errors` imports already exist.
- [x] Confirm gofmt and focused/full Go tests cannot be executed in the current environment; record this explicitly without claiming success.
- [x] Update cumulative development records and archive the plan.
- [x] Inspect latest commit and CI job-step status.

## Validation
Never report tests as passing unless they were executed. CI failures do not block further development.

## Status
Regression tests are committed. Runtime execution remains unavailable in this environment. Go CI run 50336834401 and Runner Diagnostic 50336834412 both failed with zero job steps; no tests actually ran and no passing test claim is made.
