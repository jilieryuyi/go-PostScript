# Increment 4735 — sparse SVG page-selection index allocation

- Explicit page selections now preallocate index slices from selected range lengths rather than the total source-document page count. The all-pages path retains its full-page capacity.
- This reduces temporary index memory for sparse SVG selections over very large documents while preserving caller order.
- Added a million-page synthetic regression for selection `900001,3-4`, asserting zero-based output `[900000,2,3]` and capacity three.
- Validation: pending; this GitHub-only session cannot execute Go commands.
