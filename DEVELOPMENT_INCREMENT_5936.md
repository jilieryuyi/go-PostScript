# Increment 5936 — reject zero-area SVG corpus shapes

## Change

The EPS/SVG corpus validator previously treated a shape as drawable whenever its required dimension attributes were merely non-empty. That allowed zero-area or negative-size numeric shapes to satisfy the reference-artwork check.

- Added finite-positive checks for numeric rect width/height, circle radius, and ellipse radii.
- Supports common SVG length suffixes (px, pt, pc, mm, cm, in, em, ex, and %) when checking numeric dimensions.
- Keeps non-numeric CSS length expressions accepted for compatibility.
- Added regressions rejecting zero/negative dimensions and accepting positive numeric dimensions.

## Validation

Implementation committed to `main`; local Go execution is not available in the GitHub editing environment. Do not treat the change as verified until this focused command passes:

```sh
go test ./render -run '^(TestValidateEPSCorpusSVGReference|TestEPSRepositoryCorpusSVGReferenceCoverage|TestRenderEPSRepositoryCorpusPDFPageGeometry)$' -count=1 -timeout=600s
```
