# Increment 5752: first real EPS corpus conversion regression

## Evidence from the previous increment

The latest root `debug.log` was produced after pulling `73a970f`. The focused VM and Render tests both exited successfully:
- `vm`: ok (0.061s)
- `render`: ok (0.133s)

This validates the DeviceN chunked multi-pixel and truncated-row regressions after the fixture geometry correction.

## Real corpus sample selected

Added a bounded integration regression for:
- Source: `eps/icons/outline/grid-goldenratio.eps`
- PNG reference: `eps/icons/outline/grid-goldenratio.png` (300×300)
- SVG reference: `eps/icons/outline/grid-goldenratio.svg` (present)
- PDF reference: `eps/icons/outline/grid-goldenratio.pdf` (present)

The source is a small Cairo-generated EPS with vector strokes and a 150×150 point bounding box. Its same-name PNG reference is 300×300, so the regression renders at 144 DPI and checks matching raster dimensions.

## Changes

- Added `TestRenderEPSRepositoryCorpusGridGoldenRatio` in `render/render_test.go`.
- Reads the checked-in EPS and its same-name PNG reference, renders PNG at 144 DPI, verifies exact dimensions against the reference and verifies the result is not fully transparent.
- Confirms the same-name SVG and PDF references are present, and smoke-tests this source through the SVG and PDF output backends.
- The test does not claim pixel-level PNG equality or semantic SVG/PDF reference comparison; those remain separate follow-up work. Reference files are never modified.

## Validation status

The test is committed but has not been executed in the current environment. The prior log predates this new corpus regression. Run the focused command below and inspect the newly generated root `debug*.log`.

