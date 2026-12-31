# Increment 5802: compare generated SVG page dimensions with EPS bounds

## Change

Strengthened `TestRenderEPSRepositoryCorpusPDFPageGeometry`, which already renders 44 deterministic real EPS files selected from the repository's `eps/` corpus and parses each source's DSC page bounds.

For every sampled EPS, the generated SVG root `width` and `height` must now match the parsed EPS page width and height within 0.01 PostScript points. This closes the previous gap where a positive viewport and a self-consistent `viewBox` could still be dimensionally wrong relative to the source page.

The existing same-name SVG reference validation remains independent: reference SVGs may be translated or tightly cropped, so their own viewBox dimensions are not incorrectly equated with the EPS page dimensions.

## Validation

The latest root `debug.log` ran the corpus/index/PDF-geometry group against commit `3bf8484309fdc863f1f6d3e716c71ec56e40eeb4` and exited 0. It verified all 7,823 EPS/SVG pairs (7,816 valid references and seven explicitly tracked incomplete placeholders) and passed all 44 deterministic EPS samples. The generated SVG width/height versus parsed EPS page-bounds assertions passed for every sample, along with the existing PNG/JPEG/raster/PDF checks. The render test ended PASS (14.221s).

**Status: COMPLETE / VERIFIED LOCALLY.**

Increment 5801's direct fractional/invalid viewport tests were not part of the logged command and remain pending; Increment 5802 does not claim those tests passed.

**Next focused command:**

```sh
go test ./render -run '^TestSVGPageViewport' -count=1
```
