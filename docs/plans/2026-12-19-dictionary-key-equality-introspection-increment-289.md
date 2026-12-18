# Increment 289 — dictionary key identity and introspection consistency

## Goal
Make scalar dictionary key equality reliable and verify that dictionary introspection operators report consistent length/capacity/presence semantics.

## Audit findings
- Dictionary key matching is centralized in equalDictionaryKey and reused by Get/Put/Delete/CopyFrom.
- Real keys currently use IEEE ==. This makes NaN non-reflexive: a NaN key can be inserted but cannot subsequently be found, replaced, or deleted.
- Signed zero compares equal, which is appropriate for numeric key equality.
- length and maxlength both support dictionaries; known delegates to Get; where delegates to dictionary-stack Find. Add operator-level contract tests for these shared semantics.
- Dictionary iteration operator forall is not currently exposed in the operator implementation; do not invent a new operator in this increment.

## Scope
- Reject NaN real dictionary keys at validation time so accepted keys always have reflexive equality.
- Preserve signed-zero equivalence and infinity handling as currently represented by float64.
- Add object tests covering NaN rejection across Put/Get/Delete/CopyFrom, signed-zero replacement/lookup, and encoded-name equality.
- Add VM tests for length/maxlength/known/where consistency, including missing keys and access restrictions.
- Keep tests grouped in existing object/object_test.go and vm/vm_test.go.
- Archive plan, status, and development log.

## Checklist
- [x] Audit dictionary key comparison and introspection operators.
- [ ] Reject non-reflexive NaN real keys consistently.
- [ ] Add scalar-key equality and encoded-name tests.
- [ ] Add VM introspection contract tests.
- [ ] Archive status and development log.
- [ ] Inspect CI and report validation evidence accurately.

## Validation policy
Do not claim formatting or tests pass without execution evidence. CI failures without steps/logs do not block implementation.
