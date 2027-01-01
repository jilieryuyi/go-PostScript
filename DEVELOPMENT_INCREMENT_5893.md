# Increment 5893 — JPEG Reader parity at reference output geometry

## Change

- Extend the real `brand-parsinta.eps` JPEG-versus-PNG reference regression to run both `RenderJPEG` and `RenderJPEGReader` with the same explicit output dimensions and JPEG quality.
- Require matching format/page metadata and byte-identical encoded output before checking decoded JPEG dimensions and foreground overlap against the same-name PNG reference.
- This closes a gap left by the default-size Reader parity regression: option-driven output geometry is now checked through the Reader entry point too.

## Validation

Verified by the updated repository-root `debug.log` on this exact revision: `go test ./render -run '^TestRenderEPSBrandParsintaInlineASCII85JPEGMatchesPNGReference

```sh
go test ./render -run '^TestRenderEPSBrandParsintaInlineASCII85JPEGMatchesPNGReference$' -count=1 -timeout=120s
```
 -count=1 -timeout=120s` passed (`render 2.724s`, exit 0).

```sh
go test ./render -run '^TestRenderEPSBrandParsintaInlineASCII85JPEGMatchesPNGReference$' -count=1 -timeout=120s
```
