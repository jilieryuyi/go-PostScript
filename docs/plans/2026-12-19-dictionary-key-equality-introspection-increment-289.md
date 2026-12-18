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
- [x] Reject non-reflexive NaN real keys consistently.
- [x] Add scalar-key equality and encoded-name tests.
- [x] Add VM introspection contract tests.
- [x] Archive status and development log.
- [ ] Inspect CI and report validation evidence accurately.

## Validation policy
Do not claim formatting or tests pass without execution evidence. CI failures without steps/logs do not block implementation.


## Implementation record
- `validateDictionaryKey` now rejects NaN real keys. This prevents successful insertion of a key that cannot match itself during lookup, replacement, deletion, or copying.
- Signed zero remains equivalent under numeric equality; tests verify replacement and lookup through both +0 and -0.
- Added encoded system-name equality tests using equal index/literal pairs.
- Added malformed-source CopyFrom atomicity coverage for a NaN key injected into the internal source entries.
- Added VM tests confirming dictionary length, maxlength, known, and where report consistent values; access-denied lookup paths preserve operands.
- Tests remain grouped in `object/object_test.go` and `vm/vm_test.go`.
- Implementation commit: `6aca8a109b41fea66bf9f20d82ec9b0e80029604`.
- Test commits: `85e9c2b49d5f972481dc5e3b3d9aa9d696ecba24`, `63d68714b28c4b83b3520b0801a6cc11305d1783`.
- gofmt and local Go tests have not been run in this environment.


## CI inspection record
- Go CI run `50350596170`, job `155326535076` (`test`): failed; `steps` and `logs_url` are null.
- Runner Diagnostic run `50350596281`, job `155326535507`: failed; `steps` and `logs_url` are null.
- No evidence that gofmt or Go tests were actually executed.
