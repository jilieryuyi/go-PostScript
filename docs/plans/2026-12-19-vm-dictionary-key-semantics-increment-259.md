# Increment 259 — dictionary key semantics and capacity reuse

## Goal
Verify and strengthen the dictionary key contract across object and VM operators, and ensure deletion reliably frees reusable capacity.

## Findings
- Dictionary keys are scalar objects: null, integer, real, boolean, string, name variants, and encoded system names.
- Composite keys are intentionally rejected because the object model has no reference-identity key semantics.
- VM get/put/known/undef delegate to Dictionary.Get/Put/Delete, so key consistency should be enforced at the object layer.
- Delete compacts the ordered entry slice, but explicit capacity-reuse and all-supported-key round-trip coverage is incomplete.

## Scope
- Add table-driven CRUD/equality coverage for each supported scalar key kind, including distinctions between StringKind and name kinds.
- Verify deletion preserves insertion order and immediately frees a slot for a subsequent insertion.
- Verify VM get/put/known/undef use the same supported scalar key contract and preserve operands on rejected composite keys.
- Verify VM copy rejects mixed dictionary/non-dictionary operands without consuming stack operands.
- Keep tests in existing object/object_test.go and vm/vm_test.go; do not add test files.
- Only change production behavior if tests expose a concrete semantic defect.

## Checklist
- [x] Inspect dictionary key validation/equality and VM dictionary operators.
- [x] Confirm current test files are grouped by module.
- [x] Add round-trip coverage for null, integer, real, boolean, string, name, literal-name, immediate-name, and encoded-name scalar keys.
- [x] Add deletion/capacity-reuse and insertion-order tests, including absent-key deletion.
- [x] Add VM get/put/known/undef key-contract and mixed-copy failure atomicity tests.
- [x] Inspect local tool availability and CI: Go 1.23.2 exists but the repository is not checked out in the local container; Go CI run 50338398057 and Runner Diagnostic 50338398077 both fail with zero job steps.
- [x] Update cumulative plan, log, status, and this plan.

## Validation
Do not claim Go tests passed unless they actually ran. CI failures with zero steps are infrastructure failures and do not block development.
