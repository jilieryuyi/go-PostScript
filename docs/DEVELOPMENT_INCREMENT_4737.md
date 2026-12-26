# Increment 4737 — reuse parsed page-selection state in raster backends

- PNG/JPEG selected-page renderers now pass their already parsed `pageSelection` into the shared callback renderer, avoiding a second parse, sort, and sorted-range copy.
- The surface-returning `renderPagesSelected` wrapper parses its string selector once and passes the parsed state to the same helper.
- The optimization removes redundant O(r log r) selector preparation for r explicit ranges; page delivery and caller-requested output order are unchanged.
- Validation: pending. The user-reported full-suite pass applies to the preceding Increment 4736 HEAD, not this change.
