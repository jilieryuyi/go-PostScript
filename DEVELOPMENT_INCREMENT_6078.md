# Increment 6078 — render every flat PostScript sample to PDF

## Change

- Extended `TestRenderPSamplesAllPDFReferenceContent` in the existing `render/eps_pdf_reference_test.go`.
- Retained the validation of each same-name PDF reference: signature, positive MediaBox, and non-empty decoded page content.
- Additionally render every paired real EPS source in `eps/ps-samples` with the public `RenderPDF` API.
- Require the generated PDF signature, compare its MediaBox dimensions with parsed EPS page bounds (0.01 pt tolerance), and decode its page content stream to ensure it is non-empty.
- This turns the flat PostScript sample check into an actual end-to-end EPS-to-PDF conversion regression instead of validating only the reference artifacts.

## Validation

- **Pending local execution:** `go test ./render -run '^TestRenderPSamplesAllPDFReferenceContent$' -count=1 -timeout=180s`.
- The connected GitHub editing environment cannot run Go tests; no passing result is claimed.
