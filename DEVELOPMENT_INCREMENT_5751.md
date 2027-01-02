# Increment 5751: correct multi-pixel DeviceN image geometry

## Supplied test evidence

The root `debug.log` was generated after pulling commit `ed1d059`. The focused VM regression passed, while both multi-pixel Render regressions failed. PNG output contained only one painted pixel and transparent pixels elsewhere; the truncated-row case also failed to preserve the intended complete scanline. The log does not establish success for these Render cases.

## Root cause in the Render test fixtures

Compared the failing 3×2 Render fixtures with the repository's passing 3×2 ImageType 1 chunky-image regression fixture. The failing DeviceN fixtures used `ImageMatrix [3 0 0 -2 0 2]`, while the established 3×2 Render convention uses `[1 0 0 -1 0 2]`. In this renderer, the former scales the per-pixel image placement beyond the 3×2 EPS bounding box, explaining why the raster assertion sees only a tiny portion of the image. This is a fixture geometry error, not evidence that the VM's packed DeviceN sample decoder is wrong.

## Changes

- Corrected the image matrix in both the complete and truncated 3×2 multi-pixel DeviceN Render fixtures to match the repository's established unit-pixel ImageType 1 fixture geometry.
- No production code changed.

## Validation status

The supplied log predates this matrix correction. The current environment did not execute Go tests; this change is committed but remains unverified. Run the focused VM and Render regressions below and inspect the resulting root `debug*.log` before making any production decoder changes.

Real-file validation remains required: prioritize actual `.es` and `.eps` samples under `/eps`, and compare rendered/converted outputs against same-name `.png`, `.svg`, or `.pdf` references wherever present.
