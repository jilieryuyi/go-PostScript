# Increment 5956 — broaden deterministic EPS/PDF corpus sampling

## Goal

Increase real-document coverage in the bounded cross-backend PDF page-geometry regression without turning it into an unbounded full-corpus render test.

## Changes

- Raise the deterministic per-directory EPS/PDF sample limit in `TestRenderEPSRepositoryCorpusPDFPageGeometry` from four to five.
- Preserve sorted directory/candidate ordering and evenly spaced selection, so every directory with same-name EPS/PDF pairs remains represented.
- Each selected real EPS continues through raster, PNG, JPEG, SVG, and PDF validation, including lossless PNG pixel comparison, bounded JPEG error, SVG drawable/viewport validation, and generated PDF page/content checks.
- Reference files remain read-only.

## Validation result

The latest root `debug.log` reports 55 deterministic EPS/PDF samples, including 55 same-name SVG references, across 11 directories. The test fails only for:

`ps-samples/00dingens__Postscript__Postscript-master__Dragon6.eps`

The interpreter reports a `mul` type error at source line 33, column 21 (byte range 910–913): `numeric operator requires integer or real operands`. The other 54 selected samples pass their subtests. The focused DeviceN multi-pixel regression also passes (2.571s, exit 0).

Inspection of Dragon6 shows that its coordinate arrays are initialized from executable procedures such as `w1`, `w2`, and `w3`, then read through `get` and multiplied. The failure points to incomplete PostScript bracket-array construction semantics: executable array elements need to be evaluated when the literal array is constructed, rather than leaving a procedure/name object for later numeric arithmetic. This is a VM semantic issue, not a bad PDF/SVG reference and not a reason to silently exclude the sample.

**Status: IMPLEMENTED / LOCAL VALIDATION FAILED — follow-up VM array-construction fix required.**

## Next

Implement and test evaluation of executable elements during `[ ... ]` array construction while preserving the resulting array's literal (non-executable) attribute and existing stack/error semantics. Keep Dragon6 in the real-corpus regression as the acceptance fixture.


## Follow-up implementation — source array construction semantics

The latest user-provided `debug.log` confirms the focused DeviceN regression passes, but the 55-sample corpus test still fails only on Dragon6 at `mul` (54 other EPS samples pass). The root cause is now addressed in the VM model: source-level bracket arrays are distinguished from already-materialized binary arrays, their child objects are scheduled for normal execution, and a continuation collects the resulting operands into a non-executable runtime array. Nested and empty bracket arrays are covered, along with a procedure-valued element used by Dragon6's pattern.

This follow-up is implemented but awaits local validation. It does not alter binary object sequence arrays or executable-array dispatch.

**Follow-up status: IMPLEMENTED / LOCAL VALIDATION PENDING.**


## Local validation follow-up

The latest root `debug.log` now shows the repaired implementation passing the full deterministic corpus: all 55 selected EPS/PDF samples pass, including `Dragon6.eps`; the focused DeviceN multi-pixel cross-backend test also passes (2.998s, exit 0). This validates the Dragon6 acceptance path that previously failed at `mul`.

The log does not contain the two new VM unit-test names for bracket-array evaluation, so those focused unit tests remain pending. A further regression is being added to verify that array construction preserves pre-existing operand-stack values and stores procedure literals as procedure objects without invoking them.

**Corpus follow-up status: VERIFIED. VM unit-test status: LOCAL VALIDATION PENDING.**
