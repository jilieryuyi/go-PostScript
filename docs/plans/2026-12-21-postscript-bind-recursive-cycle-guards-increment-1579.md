# Increment 1579 — bind recursive composite cycle protection

## Findings
- bind recursively traverses nested procedures and executable arrays.
- Composite objects can share child slices and can be self-referential; the current recursive helper has no active-path cycle detection and can recurse indefinitely on a cyclic executable composite.

## Implementation
- [ ] Add recursion-path tracking based on child-slice identity; reject only cycles on the active recursion path.
- [ ] Preserve valid repeated/shared composite references in separate branches.
- [ ] Add grouped regression tests for self-referential executable arrays and shared acyclic arrays in existing vm/vm_test.go.
- [ ] Verify formatting, focused/full tests, race, fuzz, vet, and hosted CI.

## Acceptance
Cyclic executable composite graphs return a descriptive bind error without consuming or mutating the procedure operand. Shared acyclic references remain bindable.
