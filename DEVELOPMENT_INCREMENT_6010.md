# Development Increment 6010: compare outline EPS PNG output with references

## Goal
Extend lossless raster fidelity checks from filled icons to representative real outline EPS samples.

## Changes
- Add `TestRenderOutlineEPSPNGMatchesReferences` for the same eight outline samples already used by the JPEG/PDF/SVG geometry checks: 12-hours, 123, 24-hours, 2fa, 360-view, 3d-cube-sphere, accessible, and acorn.
- Reuse the existing real EPS/PNG comparison helper. It composites transparency over white, normalizes generated pixels with area-weighted grayscale resampling, and enforces the established 24/255 mean absolute error bound.
- No production rendering code changes.

## Validation
**Pending local validation.** Focused command:

```sh
go test ./render -run '^TestRenderOutlineEPSPNGMatchesReferences$' -count=1 -timeout=180s
```
