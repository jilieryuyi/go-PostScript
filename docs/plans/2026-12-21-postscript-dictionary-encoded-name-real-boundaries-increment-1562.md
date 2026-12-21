# Increment 1562 — encoded-name and real-key boundaries

## Goal
Extend dictionary copy key coverage to encoded system names and floating-point boundary values.

## Scope
- Encoded system-name keys resolve to the same identity as their canonical literal-name form.
- Canonical lookup works in both directions after copy.
- Positive and negative zero compare as equal real keys.
- Positive and negative infinity remain valid real keys and only match the same infinity.
- Integer/real comparison does not alias out-of-range real values to int64 boundaries.

## Acceptance
- [ ] Encoded-name alias replacement is covered.
- [ ] Canonical name lookup is verified after copy.
- [ ] Signed-zero replacement is covered.
- [ ] Infinity identity and non-aliasing with integer keys are covered.
- [ ] int64 boundary conversion is covered.
- [ ] Hosted CI result inspected.

## Implementation record
- Added all planned regressions in `vm/vm_test.go`.
- Current comparison and canonicalization implementation required no production changes.
