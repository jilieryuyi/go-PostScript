# Increment 5930 — correct SVG reference coordinate-origin comparison

## Evidence

The real `brand-parsinta.eps` test reported generated SVG `viewBox min-y=0` and same-name pstoedit SVG reference `min-y=612`. The source EPS page is 180×180 points. The generated backend uses a page-local SVG coordinate system; the reference preserves the original PostScript-space Y coordinates (612..792).

The origin difference is expected and does not indicate a viewport-size mismatch. Comparing raw origins across these renderers was an invalid assertion.

## Change

- Remove minimum-X/minimum-Y equality comparisons from `TestRenderBrandParsintaEPSSVGMatchesReference`.
- Continue parsing all four viewBox values and rejecting non-finite origins or dimensions.
- Retain comparisons for physical width/height and viewBox width/height, plus non-empty drawable-content checks.
- Do not alter SVG renderer coordinate output or weaken dimensional checks.

## Validation

- Implementation committed; focused local validation pending.
- Command: `go test ./render -run '^TestRenderBrandParsintaEPSSVGMatchesReference$' -count=1`.
