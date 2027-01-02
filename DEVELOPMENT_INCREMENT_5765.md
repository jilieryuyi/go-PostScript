# Increment 5765: expand EPS/SVG geometry corpus with aerial-lift

## Change

Added the repository's real `eps/icons/filled/aerial-lift.eps` source and same-name `.svg` reference as a named subtest of `TestRenderEPSRepositoryCorpusAdCircleSVGGeometry`.

The fixture uses the existing shared corpus helper. It checks the EPS page bounds, the reference and generated SVG viewBox dimensions (0.01 pt tolerance), and requires vector path content in both SVG documents.

The EPS BoundingBox is `22 22 158 166`, yielding `136 × 144 pt`; the checked-in reference SVG has a `136 × 144` viewBox. The icon contains multiple curved and straight segments, so it broadens the corpus beyond the prior four fixtures.

This is structural geometry coverage, not a claim of pixel-level or path-by-path equivalence.

## Validation

**Verified by local test.** The root `debug.log` fast-forwarded to `28cad603` and ran the combined SVG/PNG corpus command. The `aerial-lift` SVG subtest passed alongside `ad-circle`, `adjustments-horizontal`, `ad`, and `adjustments`; the package result was `ok github.com/jilieryuyi/go-PostScript/render 2.398s` (exit 0).
