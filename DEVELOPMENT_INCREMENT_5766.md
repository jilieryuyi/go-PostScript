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

**Pending local execution.** The root `debug.log` currently available in the repository predates this increment and cannot verify it.

Run:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusFilledIconPNGReferences$' -count=1 -v -timeout=120s
```

