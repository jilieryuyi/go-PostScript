# Increment 6085 — reject planar image sources with no complete common row

## Change

- In `resumeImageSource`, after all procedure-backed planar RGB components have been collected, compute the number of complete byte-aligned rows common to all three planes when any component ended early.
- If that common row count is zero, return PostScript `ErrRangeCheck` instead of submitting an empty partial image to the graphics state.
- If at least one complete common row exists, preserve the current behavior: render those complete rows and discard only incomplete trailing row bytes.
- This distinguishes an unusable planar source from a valid image with a truncated final row.

## Regression coverage

The focused VM tests already cover:
- EOF before the first complete row in each component;
- sub-byte partial-plane EOF in the first and later components;
- multi-chunk sub-byte partial-plane EOF;
- a 12-bit image with one complete common row plus differently chunked partial second rows.

## Validation

Run:

```sh
go test ./vm -run '^(TestColorImageOperatorPlanarProcedureSourcesRejectPrematureEnd|TestColorImageOperatorPlanarProcedureSubBytePartialPlanePrematureEndRestoresStacks|TestColorImageOperatorPlanarProcedureSubBytePartialPlanePrematureEndInLaterComponentsRestoresStacks|TestColorImageOperatorPlanarProcedureSubByteMultipleChunksPrematureEndRestoresStacks|TestColorImageOperatorPlanar12BitProcedureUnequalChunkPartialRowEOFEachComponent)$' -count=1 -v
```

The connected GitHub editing environment cannot execute Go tests. No local pass is claimed. The current GitHub Actions run is blocked at the repository-wide formatting check before its test step, so the focused command must be run locally after syncing.

## Context

The previous CI race run showed that the tests expecting `ErrRangeCheck` on zero complete rows instead received nil. The existing 12-bit partial-row regression confirms that a complete common first row must still be retained. This change preserves that behavior while rejecting the zero-row case.
