# EPS corpus testing

The repository-root /eps/ directory is a first-class real-world test corpus for PostScript/EPS rendering and conversion.

## Discover inputs and references

1. Recursively enumerate .es and .eps files under /eps/; treat them as candidate source documents, not merely sample assets.
2. For each source, search beside it (and preserve its relative directory) for the same filename stem with .png, .svg, and .pdf extensions.
3. Match stems case-insensitively when appropriate for the host filesystem. Do not infer that a reference exists just because another source has one.
4. Record the exact source and reference paths in each regression or generated test report.

A source may have zero, one, two, or all three reference formats. Missing reference files are not conversion failures and must not be silently represented as successful comparisons.

## Comparison expectations

- PNG: compare decoded dimensions and pixels. Prefer exact pixel comparison when the renderer and reference share the same intended rasterization; otherwise document color-space, alpha, antialiasing, or rasterizer tolerances.
- SVG: parse or render the SVG and compare visible geometry, text, colors, and embedded images. Do not rely on raw XML byte equality; attribute order, formatting, IDs, and serialization may differ.
- PDF: parse or render pages and compare page count, dimensions, text/graphics, and visible appearance. Do not rely on raw PDF byte equality because object numbering, compression, metadata, and serialization can differ. The exhaustive EPS/PDF smoke check decodes generated page content and requires a recognized painting operation; this is structural validation only. A separate Poppler-based diagnostic rasterizes a bounded, evenly spaced sample of same-name EPS/PDF pairs whose physical page dimensions match, then reports mean absolute RGBA error and exact-pixel ratio. It currently establishes measurements only and deliberately enforces no visual-equivalence threshold until corpus results justify a stable tolerance. Larger print/layout references are not scaled or cropped into misleading comparisons. CI installs poppler-utils; local environments without pdftoppm skip this diagnostic explicitly.
- Other output formats: compare decoded visual content and dimensions with an explicitly documented tolerance. Lossy formats such as JPEG must not be expected to match PNG pixels exactly.

Use the checked-in same-name files as references, but preserve them unchanged. Generated conversion output belongs in temporary test directories or test-managed buffers, never over the source or reference file.

## Regression design

- Include representative files from different PostScript/EPS constructs and complexity levels; prefer broad corpus sampling before adding many near-duplicate hand-authored fixtures.
- Keep focused tests deterministic and bounded. Large or unsupported samples should be classified with a clear reason rather than silently skipped.
- Separate source parsing/rendering failures, output-encoding failures, and reference-comparison failures in diagnostics.
- Report which source files were exercised, which reference formats were available, and which comparisons actually ran.
- A test may pass conversion while a reference comparison is unavailable; report those as distinct outcomes.

## Required documentation

For each corpus-based increment, update the development plan/status/log with:
- source .es / .eps paths;
- same-name .png, .svg, and .pdf references found (including absent formats);
- output backend(s) exercised;
- comparison strategy and any tolerance;
- focused Go test command and truthful local validation status.
