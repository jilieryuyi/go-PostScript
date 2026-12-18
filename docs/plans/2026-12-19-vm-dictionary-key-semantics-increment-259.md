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
- [ ] Add scalar-key round-trip and key-kind distinction tests.
- [ ] Add deletion/capacity-reuse and insertion-order tests.
- [ ] Add VM operator key-contract and mixed-copy failure tests.
- [ ] Run or inspect formatting, tests, and CI; report execution accurately.
- [ ] Update cumulative plan, log, status, and this plan.

## Validation
Do not claim Go tests passed unless they actually ran. CI failures with zero steps are infrastructure failures and do not block development.
