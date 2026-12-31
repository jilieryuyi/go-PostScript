# Increment 5788: raster corpus smoke coverage

## 2026-12-31 — Increment 5788: exercise raster output in real EPS corpus tests

- Reviewed the newest root `debug.log`: all three focused render tests pass, including 44 same-name EPS/PDF samples across 11 directories. The formerly failing `hmmVorlage.eps` sample now passes after `rcurveto` support.
- Strengthened `TestRenderEPSRepositoryCorpusPDFPageGeometry` so each selected real EPS fixture is also sent through the raster `Render` pipeline.
- The test now requires a non-empty raster surface, matching parsed document format, and at least one non-transparent output pixel before checking generated PDF structure and EPS page geometry.
- This catches cases where PDF generation succeeds structurally but raster execution produces no visible output. It is a raster smoke test, not a pixel-equivalence comparison against reference PNGs.
- **Validation pending:** rerun the focused render corpus test after this test change. The 44/44 result in the reviewed log predates this increment's raster assertions.

