# Increment 2014 — Integer copy composite-reference identity

## Scope
Verify PostScript integer-count copy duplicates operand references without cloning the underlying composite objects.

## Regression coverage
- Managed Array reference identity.
- String reference identity.
- Dictionary reference identity.
- Procedure identity.
- Original operands remain in their original stack positions; duplicates appear in matching order.

## Acceptance criteria
- The copied stack has the expected depth and ordering.
- Each copied composite retains the exact underlying object reference or Procedure identity.
- Existing vm/vm_test.go remains the shared test location.

## Validation
- [ ] gofmt
- [ ] Focused and full Go tests
- [ ] Race detector and configured fuzz tests
- [ ] Vet and coverage
- [ ] Hosted CI terminal result

## Status
Regression test committed; local Go validation has not been executed.
