# Increment 5895 — validate PDF soft-mask image streams

## Change

- Correct the soft-mask object parser to search for actual PDF line endings rather than literal backslash-n text.
- Add a synthetic page/image regression with a DeviceRGB Flate image and a dimension-matched DeviceGray /SMask; the page-resource helper must resolve and validate the mask stream.

## Validation

Pending local execution on this exact revision:

```sh
go test ./render -run '^TestPDFPageImageObjectValidatesSoftMaskStream$' -count=1 -timeout=120s
```
