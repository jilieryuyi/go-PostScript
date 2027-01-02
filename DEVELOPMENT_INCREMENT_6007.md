# Development Increment 6007: extend JPEG reference coverage to outline EPS icons

## Goal
Validate JPEG rendering against independent same-name PNG references beyond the filled-icon subset.

## Changes
- Add eight representative real outline EPS/PNG pairs: 12-hours, 123, 24-hours, 2fa, 360-view, 3d-cube-sphere, accessible, and acorn.
- Reuse the existing JPEG comparison helper, including white compositing, aspect-ratio validation, area-weighted grayscale normalization, and the established 28/255 MAE ceiling.
- No production renderer behavior changes.

## Validation
**Pending local validation.** Focused command:

```sh
go test ./render -run '^TestRenderOutlineEPSJPEGMatchesPNGReferences$' -count=1 -timeout=180s
```
