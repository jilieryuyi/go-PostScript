# Development Increment 6008: validate outline EPS-to-PDF references

## Goal
Extend real-file PDF backend verification to outline icons, complementing the existing filled-icon PDF reference checks.

## Changes
- Add eight representative real outline EPS/PDF pairs: 12-hours, 123, 24-hours, 2fa, 360-view, 3d-cube-sphere, accessible, and acorn.
- Validate each same-name PDF signature, positive MediaBox dimensions, and non-empty page content stream.
- Confirm the reference PDF page can contain the EPS page bounds.
- Render each EPS through the PDF backend and verify its MediaBox matches the parsed EPS page bounds and its page content stream is non-empty.
- No production renderer behavior changes.

## Validation
**Pending local validation.** Focused command:

```sh
go test ./render -run '^TestRenderOutlineIconEPSPDFPageGeometryReferences$' -count=1 -timeout=180s
```
