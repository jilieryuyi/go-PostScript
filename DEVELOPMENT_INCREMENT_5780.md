# Increment 5780: discover real EPS/PDF reference pairs automatically

## Changes

Replaced the manually maintained 30-entry fixture table in `render/eps_pdf_reference_test.go` with directory discovery under `eps/icons/filled`. Every `.eps` source is now paired with a same-stem `.pdf` reference when present. Missing references are logged and skipped; directory/stat errors and an empty pair set remain hard failures.

The existing per-pair checks are unchanged: reference PDF signature and positive MediaBox, generated PDF signature, page content reference and nonempty content stream, and generated MediaBox dimensions matching the EPS bounds. This remains a structural/page-geometry check, not pixel-level PDF visual equivalence.

## Validation

- **Pending:** `go test ./render -run '^TestRenderEPSRepositoryCorpusPDFPageGeometry$' -count=1 -v -timeout=120s`.
- This GitHub editing session cannot execute local Go tests. No test pass is claimed for this change.

