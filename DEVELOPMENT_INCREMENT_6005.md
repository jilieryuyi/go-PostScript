# Development Increment 6005: broaden filled EPS PNG reference geometry

## Goal
Increase real-file raster compatibility coverage beyond the initial alert-icon subset using repository-owned EPS sources and their same-name PNG references.

## Changes
- Extend the existing consolidated filled-EPS reference regression from 19 to 27 paired samples.
- Add alien, alignment-box variants, analyze, aperture, app-window, and apple artwork to exercise additional filled silhouettes and path layouts.
- Reuse the existing pixel-level grayscale comparison and area-weighted resolution normalization; do not introduce duplicate test infrastructure.

## Validation
The user-provided root `debug.log` confirms the expanded 27-sample regression passed after syncing commit `d84580b` (`render 3.465s`, exit 0). All eight added EPS/PNG pairs are included in the successful run.

**Status: VERIFIED.**
