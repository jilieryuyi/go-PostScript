# Development increment 4556 — EPS page-trailer deferred bounds across backends

## Scope

Cover the DSC pattern where page-level `%%PageBoundingBox` and `%%PageHiResBoundingBox` are declared as `(atend)` in the page body and their actual values are supplied in that page's `%%PageTrailer` section.

## Regression coverage

- Two pages declare both page bounds as `(atend)`.
- Each page trailer supplies distinct integer and fractional HiRes bounds.
- `document.PageBoundsAt` must resolve the HiRes rectangle belonging to the correct page.
- Raster output must preserve each page's expected dimensions and painted color.
- SVG output must preserve each page's own viewBox.
- PDF output must preserve each page's own MediaBox.

## Validation

```sh
gofmt -w render/render_test.go
go test ./render -run '^TestRenderPageTrailerBoundsAtEndAcrossBackends$' -count=1
go test ./... -json -timeout=300s
```

The user subsequently reported `go test ./... -json -timeout=300s` passing with this regression included. Increment 4556 is complete based on that reported validation.

