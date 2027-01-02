# Development increment 4554 — EPS trailer HiResBoundingBox conversion

## Scope

Verify that DSC bounding-box values deferred with `(atend)` are resolved from `%%Trailer` and used consistently by every public output backend.

## Regression fixture

- EPS header declares both `%%BoundingBox: (atend)` and `%%HiResBoundingBox: (atend)`.
- Trailer supplies distinct integer and fractional boxes with a negative lower-left origin.
- A red filled page rectangle exercises the translated page coordinate system.

## Assertions

- `Render` reports the trailer HiRes box and paints the expected raster center.
- PNG at 144 DPI is 40×40; JPEG at default DPI is 20×20.
- SVG viewport and fill preserve the resolved geometry and paint.
- PDF MediaBox and fill operators preserve the resolved geometry and paint.

## Validation

The user reported `go test ./... -json -timeout=300s` passing after Increment 4553. This increment was added afterward and remains unverified until run.

```sh
gofmt -w render/render_test.go
go test ./render -run '^TestRenderEPSAtEndHiResBoundingBoxAcrossBackends$' -count=1
go test ./... -json -timeout=300s
```

