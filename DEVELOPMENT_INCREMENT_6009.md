# Development Increment 6009: validate generated outline EPS-to-SVG viewports

## Goal
Verify SVG output from real outline-icon EPS sources, including meaningful drawable content and page-aligned viewport geometry.

## Changes
- Add eight representative real outline EPS fixtures: 12-hours, 123, 24-hours, 2fa, 360-view, 3d-cube-sphere, accessible, and acorn.
- Render each source through the SVG backend.
- Reuse the SVG XML/drawable-content validator and viewBox parser.
- Compare generated viewBox aspect ratio with the parsed EPS page-bounds aspect ratio using a relative tolerance.
- No production renderer behavior changes.

## Validation
**Pending local validation.** Focused command:

```sh
go test ./render -run '^TestRenderOutlineIconEPSSVGViewportMatchesPageBounds$' -count=1 -timeout=180s
```
