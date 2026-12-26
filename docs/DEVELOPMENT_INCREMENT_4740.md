# Increment 4740 — selected-range endpoint overflow safety

- Explicit raster result assembly exits after the inclusive final page, preventing a MaxInt loop increment from wrapping.
- Added a regression selecting exactly the largest representable page number.
- Corrected helper comment placement.
- Validation pending: gofmt, focused tests, full suite, and go vet.
