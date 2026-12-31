# Increment 5881 — exact output-budget boundary across vector Readers

## Change
- Extended `TestRenderEPSBrandParsintaInlineASCII85VectorReaderParity` for the real `eps/icons/outline/brand-parsinta.eps` fixture.
- PNG, SVG, and PDF Reader entry points are each exercised with `MaxOutputBytes` exactly equal to the byte-slice backend output length.
- Each exact-budget call must succeed, preserve the caller-owned `prefix`, and append bytes identical to the byte-slice result.
- Existing one-byte output-budget rejection and one-byte-short input-budget checks remain in place.

## Validation
- **Pending:** `go test ./render -run '^TestRenderEPSBrandParsintaInlineASCII85VectorReaderParity$' -count=1 -timeout=120s`.
- GitHub repository editing cannot execute Go tests; no local pass is claimed.

## Next
- Inspect the next root `debug*.log`. After this boundary passes, continue strengthening actual SVG/PDF payload fidelity against same-name EPS reference assets rather than repeating API parity checks.
