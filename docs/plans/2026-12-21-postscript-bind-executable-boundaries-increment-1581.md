# Increment 1581 — bind executable traversal boundaries

## Findings
- bind must recurse into executable arrays, but literal arrays are data and must not be rewritten.
- Executable names that do not resolve to operator objects must remain names.

## Implementation
- [x] Add grouped regression tests for literal inline/reference-backed arrays and unresolved executable names in vm/vm_test.go.
- [ ] Keep tests in the existing VM test file.
- [ ] Verify formatting, focused/full tests, race, fuzz, vet, and hosted CI.

## Acceptance
bind rewrites only operator-resolving executable names in the procedure's executable traversal graph; literal nested arrays and unresolved names remain unchanged.
