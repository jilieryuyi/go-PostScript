# Increment 5879 — enforce output budgets on real EPS PDF page-selection Reader

## Change
- Extended `TestRenderEPSBrandParsintaPDFPageSelectionReaderParity` using the repository's real `brand-parsinta.eps` inline ASCII85/Flate fixture.
- Added a one-byte `MaxOutputBytes` case to `RenderPDFPageSelectionReader`.
- Preloaded the destination with `prefix`; the regression requires `ErrOutputTooLarge`, unchanged prefix bytes, and no more than one newly appended byte.
- Retained the existing exact PDF byte parity against `RenderPDFPageSelection` and strict `MaxInputBytes` rejection check.

## Validation
- **Pending:** `go test ./render -run '^TestRenderEPSBrandParsintaPDFPageSelectionReaderParity$' -count=1 -timeout=120s`.
- This GitHub editing session cannot execute Go tests; no passing result is claimed.

## Next
- Inspect the next root `debug*.log` for the focused test result.
- If it passes, continue strengthening real EPS cross-backend fidelity checks, prioritizing PDF/SVG resource and geometry parity against same-name corpus references.
