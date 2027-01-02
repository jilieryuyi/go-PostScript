# Increment 1581 — bind executable traversal boundaries

## Findings
- bind must recurse into executable arrays, but literal arrays are data and must not be rewritten.
- Executable names that do not resolve to operator objects must remain names.

## Implementation
- [x] Add grouped regression tests for literal inline/reference-backed arrays and unresolved executable names in vm/vm_test.go.
- [ ] Keep tests in the existing VM test file.
- [x] Add an end-to-end VM regression proving bind traverses reference-backed arrays produced by object.Convert for a BOS sequence.
- [ ] Verify formatting, focused/full tests, race, fuzz, vet, and hosted CI.

## Acceptance
bind rewrites only operator-resolving executable names in the procedure's executable traversal graph; literal nested arrays and unresolved names remain unchanged.

## Increment 1581 follow-up — BOS integration
- [x] Added a VM-level integration test that converts a binary object sequence containing a procedure with a reference-backed executable array, then verifies bind replaces the contained operator name.
- [ ] Await hosted CI.
