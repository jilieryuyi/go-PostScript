# Increment 5813: reconcile outline corpus timeout evidence

## 2027-01-01 — Increment 5813: reconcile latest outline corpus timeout and isolate SVG performance

Re-read the current root `debug.log` at `main` (HEAD before this documentation update: `cb7f05c941c2ebe0a2b7283827a01094a520b4df`). The log contains one combined command:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusOutlineIcon(PNGReferences|SVGGeometryReferences)$' -count=1 -v -timeout=600s
```

The exact recorded outcomes are:

- Outline PNG: 5,749 subtests passed; only `brand-parsinta` failed with `document: parse PostScript source: lexer: invalid byte in hexadecimal string at 102:60`. The process did not produce a package-level pass because the shared test process later timed out.
- Outline SVG: it began only after the PNG group and reached `droplet-flame` before the same 600-second process deadline. The timeout stack is in `graphics.State.clipContains` / `clipContainsPaths` / `pointInPath`, called by `drawSegmentAffine` while stroking. The SVG corpus result is unknown, not a pass or a completed failure count.

This updates the earlier Increment 5812 note: the latest log reached `droplet-flame`, not `gauge`. It also makes the SVG performance hotspot concrete: every candidate device pixel in affine stroke rasterization can traverse every active clip region and its path edges. The next performance investigation should preserve exact clipping semantics while avoiding repeated full path-edge traversal; do not weaken clipping or relax visual assertions.

The independent parser defect remains unchanged: `brand-parsinta.eps` contains raw current-file ASCII85 image data, and eager whole-source lexing mistakes legal payload bytes for PostScript syntax. No source-code fix or local test pass is claimed in this increment.

**Next steps:** (1) implement a correct currentfile ASCII85 data-stream boundary and add the real-EPS regression; (2) investigate a semantics-preserving clip-query acceleration for affine strokes; (3) run the outline SVG corpus independently so its timeout is not consumed by PNG. Keep the PNG and SVG test processes separate.

**Independent SVG command:**

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusOutlineIconSVGGeometryReferences$' -count=1 -v -timeout=600s
```

**Status: 5,749/5,750 PNG subtests passed before process timeout / one reproducible parser defect / SVG run timed out with affine clipping hotspot / no production change in this diagnostic increment.**
