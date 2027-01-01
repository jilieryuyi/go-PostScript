# Increment 5897 — assert exact PDF soft-mask alpha samples

## Change

- Independently decode the synthetic PDF soft-mask XObject after validating the page image resource graph.
- Require a single grayscale channel and exact alpha samples `00 40 80 ff` for the 2x2 mask plane.
- This checks actual decoded sample content, in addition to stream integrity, dimensions, and sample count.

## Validation

Increment 5896's focused soft-mask regression passed in the latest root `debug.log` (`render 2.483s`, exit 0). The new exact-value assertion has not yet been run:

```sh
go test ./render -run '^TestPDFPageImageObjectValidatesSoftMaskStream$' -count=1 -timeout=120s
```
