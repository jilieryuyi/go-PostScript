# Increment 4739 — remove redundant raster page-index allocation

- Recorded the user-reported full-suite pass after Increment 4738 on parent HEAD afb3de3139d499648fc47dab89427787940ac3de.
- Added `orderedEncodedPageResults` to assemble PNG/JPEG selection output directly from caller-ordered ranges, avoiding a temporary page-index slice for explicit selections.
- Retained ascending source-page order for all-pages rendering.
- Added tests for reordered ranges, all-pages ordering, result capacity, and defensive missing-entry behavior.
- Validation pending: gofmt, focused tests, full suite, and go vet. No Go command was run in this GitHub-only session.
