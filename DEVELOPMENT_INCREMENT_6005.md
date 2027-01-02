# Development Increment 6005: broaden filled EPS PNG reference geometry

## Goal
Increase real-file raster compatibility coverage beyond the initial alert-icon subset using repository-owned EPS sources and their same-name PNG references.

## Changes
- Extend the existing consolidated filled-EPS reference regression from 19 to 27 paired samples.
- Add alien, alignment-box variants, analyze, aperture, app-window, and apple artwork to exercise additional filled silhouettes and path layouts.
- Reuse the existing pixel-level grayscale comparison and area-weighted resolution normalization; do not introduce duplicate test infrastructure.

## Validation
The preceding 19-sample regression passed in the user-provided root `debug.log` (render 3.921s, exit 0).
The eight added samples have matching `eps/icons/filled/*.eps` and `*.png` files in the current repository tree.

**Local validation pending:** run:

```sh
go test ./render -run '^(TestRenderAccessibleFilledEPSPNGMatchesReference|TestRenderFilledEPSPNGMatchesReferences)$' -count=1 -timeout=180s
```
