# Increment 5766: compare filled-icon PNGs against real references

## Changes

Added `TestRenderEPSRepositoryCorpusFilledIconPNGReferences` with two real repository fixtures:

| Source EPS | Same-name PNG reference | EPS page size | PNG dimensions |
|---|---|---:|---:|
| `eps/icons/filled/accessible.eps` | `eps/icons/filled/accessible.png` | 151 × 151 pt | 302 × 302 px |
| `eps/icons/filled/aerial-lift.eps` | `eps/icons/filled/aerial-lift.png` | 136 × 144 pt | 272 × 288 px |

The test renders each EPS at 144 DPI, decodes the generated and reference PNGs, requires exact dimensions, and checks foreground intersection-over-union (IoU) of at least 0.70 through the existing `rasterForegroundIoU` helper. That metric ignores transparent/white background and allows antialiasing variation; it is a coarse coverage comparison, not exact pixel or color fidelity.

Same-name SVG and PDF files also exist for both stems, but this increment does not claim new SVG/PDF comparison coverage.

## Validation

**Verified by local test.** The root `debug.log` fast-forwarded to `28cad603` and ran the combined SVG/PNG corpus command. Both PNG fixtures (`accessible`, `aerial-lift`) passed exact-dimension and foreground IoU >= 0.70 checks; all five SVG geometry fixtures passed. The package result was `ok github.com/jilieryuyi/go-PostScript/render 2.398s` (exit 0).

Run:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusFilledIconPNGReferences$' -count=1 -v -timeout=120s
```

