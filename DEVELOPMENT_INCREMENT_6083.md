# Increment 6083 — Poppler PDF visual-reference diagnostics

## Changes

- Confirmed the existing GitHub Actions workflow installs Poppler `poppler-utils`; use its `pdftoppm` binary as an independent test oracle without adding a Go runtime dependency.
- Added `TestComparePDFRasterPixels` for exact/error/dimension-mismatch metric cases and `TestRenderPSamplesPDFVisualReferenceDiagnostics` in `render/eps_pdf_reference_test.go`.
- Select up to six evenly spaced same-name EPS/PDF pairs only when the reference PDF MediaBox matches the parsed EPS physical page bounds within 0.01 pt. This avoids comparing print/layout PDFs with larger pages by silently scaling or cropping them.
- Rasterize page 1 of both generated and reference PDFs using the same Poppler executable at a bounded 512-pixel maximum dimension.
- Compare decoded RGBA pixels and report image dimensions, mean absolute channel error, and exact-pixel ratio.
- Keep reference files unchanged. Temporary PDFs and raster PNGs are written only under the test's temporary directory.
- If `pdftoppm` is not installed, the diagnostic test skips with an explicit reason. CI installs it before running tests.

## Validation and interpretation

Focused command:

```sh
go test ./render -run '^(TestComparePDFRasterPixels|TestRenderPSamplesPDFVisualReferenceDiagnostics)
```

This first increment records visual-difference measurements only; it intentionally does not claim equivalence or enforce an arbitrary error threshold before the corpus baseline is observed. The GitHub editing connection cannot execute Go tests. The current root `debug*.log` was not available in the conversation or Library; the only indexed `debug.log` and `test-results.log` are dated 2026-12-25 and 2026-12-26 and do not validate this increment.

## Corpus

- Inputs: flat `eps/ps-samples/*.eps`.
- References: same-directory, case-insensitive same-stem `.pdf` files.
- Visual sample selection: at most six evenly spaced pairs with matching EPS bounds and reference PDF MediaBox (0.01 pt tolerance).
- Backend: `RenderPDF`, rasterized with Poppler `pdftoppm` for both generated and reference pages.
- Metrics: raster dimensions, mean absolute RGBA channel error (0–255), and exact-pixel ratio.
- Exclusions: references whose physical page dimensions differ from EPS bounds remain covered by structural tests but are not distorted by scaling/cropping for this visual diagnostic.

## Next

- Run the focused diagnostic and inspect the measured per-sample error distribution.
- Select representative samples and derive explicit visual tolerances from evidence; only then promote a diagnostic metric to a pass/fail visual regression.
 -count=1 -v -timeout=180s
```

This first increment records visual-difference measurements only; it intentionally does not claim equivalence or enforce an arbitrary error threshold before the corpus baseline is observed. The GitHub editing connection cannot execute Go tests. The current root `debug*.log` was not available in the conversation or Library; the only indexed `debug.log` and `test-results.log` are dated 2026-12-25 and 2026-12-26 and do not validate this increment.

## Corpus

- Inputs: flat `eps/ps-samples/*.eps`.
- References: same-directory, case-insensitive same-stem `.pdf` files.
- Visual sample selection: at most six evenly spaced pairs with matching EPS bounds and reference PDF MediaBox (0.01 pt tolerance).
- Backend: `RenderPDF`, rasterized with Poppler `pdftoppm` for both generated and reference pages.
- Metrics: raster dimensions, mean absolute RGBA channel error (0–255), and exact-pixel ratio.
- Exclusions: references whose physical page dimensions differ from EPS bounds remain covered by structural tests but are not distorted by scaling/cropping for this visual diagnostic.

## Next

- Run the focused diagnostic and inspect the measured per-sample error distribution.
- Select representative samples and derive explicit visual tolerances from evidence; only then promote a diagnostic metric to a pass/fail visual regression.
