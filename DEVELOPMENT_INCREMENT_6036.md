# Increment 6036 — Compare Parsinta JPEG RGB samples with PNG reference

## Scope

Strengthen the real `brand-parsinta.eps` → JPEG reference regression beyond foreground overlap by measuring decoded color fidelity against the same-name PNG.

## Changes

- Keep the existing JPEG Reader/API byte-parity, dimensions, and foreground-overlap assertions.
- Composite transparent PNG reference pixels over white, matching the JPEG render background.
- Compare red, green, and blue samples at the shared reference dimensions and enforce a bounded RGB mean absolute error of 32/255.
- This catches broad color and tonal mismatches that a foreground IoU threshold alone can miss.

## Validation

Pending user-local execution:

```sh
go test ./render -run '^TestRenderEPSBrandParsintaInlineASCII85JPEGMatchesPNGReference$' -count=1
```

No local test pass is claimed. The root `debug.log` currently records only Increment 6005 and does not validate this change.

## Commit status

Implementation, focused test, and development records are committed directly to `main`.
