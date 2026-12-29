## Current continuation — Increment 5420

- Added a render-level EPS regression for procedure-backed planar RGB `colorimage` across PNG, JPEG, SVG, and PDF.
- The EPS fixture matrix is now corrected to `[1 0 0 1 0 0]`.
- The latest local run passes PNG, SVG-embedded PNG, and PDF assertions. JPEG dimensions pass, but its two-pixel per-pixel dominant-channel assertions fail because JPEG chroma subsampling blends color at this tiny width.
- Updated only the JPEG test expectations: require visible, distinct encoded samples rather than exact per-pixel channel dominance. Lossless PNG/SVG/PDF continue to verify exact source colors.
- No renderer implementation change was made.
- **Validation:** adjusted cross-backend render regression awaits a fresh local Go 1.26 run.
- **Next:** validate all four backends; then extend render-level planar colorimage coverage to packed low-bit-depth rows.

