# Increment 5945 — align partial-image sampling with page CTM

- The latest root `debug.log` confirms Increment 5944 now paints device row 0 but device row 1 remains transparent. The focused test compiles and executes; this is still a sampling-coordinate mismatch.
- Read the actual raster page CTM in `render/render.go`: for the 1×4 EPS page it maps user y to device y as `y_device = 4 - y_user`.
- The prior ImageMatrix `[1 0 0 -1 0 4]` therefore maps device y directly to image y. Device pixel row 1 is sampled at y=1.5, outside the sole complete source row.
- Corrected the fixture ImageMatrix to `[1 0 0 -0.5 0 2]`. Combined with the page CTM, this gives `y_image = 0.5*y_device`: device rows 0 and 1 sample the supplied source row, while rows 2 and 3 map to the unavailable second row.
- This increment changes only the fixture transform; renderer code was not changed in this follow-up.
- **Status: VERIFIED.** The latest root `debug.log` records the focused test passing (`render 3.226s`, exit 0).
- The passing test verifies the first two PNG output rows are opaque red and the remaining two are transparent; the SVG embeds a 1×1 complete-row PNG and retains its interpolation hint; the PDF image resource has `/Height 1` and `/Interpolate true`.
- **Verified command:** `go test ./render -run '^TestRenderEPSImageType1PartialInterpolationKeepsLastCompleteRowOpaque
 -count=1 -timeout=60s`.
