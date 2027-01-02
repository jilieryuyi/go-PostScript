# Increment 1589 — PostScript forall control-flow and snapshot regressions

## Goal
Strengthen the new `forall` implementation at its execution-boundary and control-flow edges before expanding the standard operator surface.

## Audit findings
- Array iteration snapshots through `Array.Values`, which rejects ExecuteOnly and NoAccess.
- String iteration snapshots through `String.Bytes`, which rejects ExecuteOnly and NoAccess.
- Dictionary iteration checks access explicitly and snapshots insertion-ordered entries through `Dictionary.Entries`.
- The continuation marker participates in the existing execution stack, execution budget, `exit`, and `stop` unwinding paths.
- Hosted CI #4131 for Increment 1588 is green; this increment focuses on missing regression assertions rather than assuming an implementation defect.

## Work plan
1. Add grouped tests to the existing `vm/vm_test.go` for empty arrays, procedures, strings, and dictionaries.
2. Verify `exit` terminates the nearest `forall` and leaves only the current iteration's observable effects.
3. Verify nested `forall` scopes unwind correctly and do not remove an outer loop marker.
4. Verify `stop` inside `forall` propagates through `stopped` with the expected boolean result.
5. Verify execution-budget exhaustion remains bounded during long `forall` traversals.
6. Add snapshot/aliasing regression coverage for mutation of the source composite during iteration, using the semantics already documented for this implementation.
7. Keep all VM cases in `vm/vm_test.go`; do not create a separate test file.
8. Run gofmt, focused/full tests, race, fuzz, Vet, Lexer/Parser 100% coverage, and hosted CI. Diagnose and repair any failure without stopping subsequent development.

## Acceptance
- Empty composites execute no procedure body and leave no marker behind.
- `exit`, nested iteration, and `stop` unwind only their intended control scopes.
- Budget exhaustion terminates traversal without unbounded work.
- Snapshot behavior is explicitly tested and stable.
- Hosted CI passes all configured gates.

## Progress
- [x] Audit composite read-access and snapshot construction paths.
- [x] Add grouped empty-array/string/dictionary and `exit` tests in `vm/vm_test.go`.
- [x] Add nested-`forall`, `stop/stopped`, execution-budget, and source-mutation snapshot regressions.
- [ ] Hosted CI acceptance.
