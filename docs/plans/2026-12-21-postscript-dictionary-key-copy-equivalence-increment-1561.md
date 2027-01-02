# Increment 1561 — dictionary key equivalence during copy

## Goal
Verify dictionary copy preserves PostScript key identity and performs exact scalar-key comparisons.

## Scope
- Name, literal-name, immediate-name and string key aliases merge by character sequence.
- Integer and exactly integral real keys merge.
- Large integers are not rounded through float64 during equality checks.
- Non-integral real keys remain distinct from integers.
- NaN keys are rejected by dictionary insertion.
- All copy assertions verify merge result and stable entry count.

## Acceptance
- [ ] Name aliases replace existing destination entries.
- [ ] Exact integer/real aliases replace existing destination entries.
- [ ] Precision-boundary integer and real keys remain distinct.
- [ ] Non-integral real and integer keys remain distinct.
- [ ] NaN key rejection is verified.
- [ ] Hosted CI result inspected.

## Implementation record
- Added all planned key identity and numeric precision regressions in `vm/vm_test.go`.
- Production key comparison logic required no change.
