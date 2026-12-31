# Increment 5880 — exact output-budget boundary for selected-page PDF Reader

## Change
- Extended `TestRenderEPSBrandParsintaPDFPageSelectionReaderParity` with an exact-budget success case.
- The real `brand-parsinta.eps` fixture is rendered through `RenderPDFPageSelectionReader` with `MaxOutputBytes` equal to the byte-slice PDF length.
- The destination begins with `prefix`; the test requires successful completion, unchanged prefix bytes, and exact appended-byte parity with `RenderPDFPageSelection`.
- The existing one-byte output-budget rejection case remains in place, covering the failure boundary immediately below the successful exact limit.

## Validation
- **Pending:** `go test ./render -run '^TestRenderEPSBrandParsintaPDFPageSelectionReaderParity$' -count=1 -timeout=120s`.
- GitHub repository editing cannot execute Go tests; no local pass is claimed.

## Next
- Inspect the next root `debug*.log`; if this boundary test passes, continue with PDF/SVG fidelity checks against same-name corpus references.
