# Increment 5944 — correct partial-image fixture device placement

- The latest root `debug.log` confirms the Increment 5943 fixture matrix still produces transparent output at device row 0. The test compiles and executes; this is a pixel-placement failure, not a build failure.
- Re-evaluated PostScript `ImageMatrix` semantics against the EPS page transform. `ImageMatrix` maps user coordinates to image coordinates, so a positive vertical scale in the previous fixture was not the inverse transform needed to place the image at the top of the raster page.
- Changed the fixture to `[1 0 0 -1 0 4]`. Combined with the EPS page CTM for the 1×4 bounding box, this maps the two source image rows to device rows 0–1; missing rows remain outside the supplied source data.
- This increment changes only regression fixture geometry. It does not claim a renderer fix or successful validation.
- **Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**
- **Focused command:** `go test ./render -run '^TestRenderEPSImageType1PartialInterpolationKeepsLastCompleteRowOpaque$' -count=1 -timeout=60s`.
