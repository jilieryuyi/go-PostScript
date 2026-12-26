# Development increment 4550 — JPEG short-write integrity

## Scope

Harden the raster JPEG encoder's output contract to match the PNG encoder.

## Implementation

- Route JPEG encoding through the existing short-write-detecting writer.
- Convert a destination response of `n < len(p), err == nil` into `io.ErrShortWrite`.
- Preserve encoder errors and wrap them with the existing raster context.
- Add a regression test using a deliberately non-conforming writer that silently truncates each write.

## Validation

The connected GitHub editing environment does not provide a Go runtime. The change is committed but has not been locally executed here. Run:

```sh
gofmt -w raster/surface.go raster/surface_test.go
go test ./raster -run 'TestJPEGEncoderRejectsSilentShortWrites|TestSurfaceEncodingValidation' -count=1
go test ./... -json -timeout=300s
go vet ./...
```

## Status

Implementation and regression coverage committed; runtime validation pending.
