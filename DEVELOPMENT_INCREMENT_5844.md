## Increment 5844 — assert streamed EPS vector-document image payloads

- Strengthen the existing `brand-parsinta.eps` cross-backend regression beyond successful parsing and file signatures.
- Require generated SVG output to contain page `viewBox` geometry and an actual embedded `image` element; require the same-name reference SVG to expose page geometry.
- Require generated PDF output to contain a page MediaBox, an Image XObject, and a page-content XObject paint invocation; require the reference PDF to contain page geometry.
- This verifies that the streamed raster payload survives both document backends as content, not merely as an empty SVG/PDF shell. It does not claim pixel-identical agreement with the reference SVG/PDF.
- **Validation pending:** `go test ./render -run '^TestRenderEPSBrandParsintaInlineASCII85Image$' -count=1 -v -timeout=120s`. Inspect the next root `debug*.log` before marking this increment verified.
