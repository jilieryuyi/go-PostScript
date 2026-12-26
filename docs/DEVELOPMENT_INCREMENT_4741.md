# Increment 4741 — PDF page-selection endpoint overflow safety

- PDF explicit and all-pages iteration now stop immediately after the inclusive terminal page.
- Added a regression selecting the largest representable page number from a sparse captured-page map.
- Preserves caller order and existing validation errors.
- Validation pending: gofmt, focused PDF tests, full suite, and go vet.
