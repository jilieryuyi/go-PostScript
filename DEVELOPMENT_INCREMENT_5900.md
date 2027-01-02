# Increment 5900 — assert real EPS PDF image dimensions

## Change

- Extend the real `eps/icons/outline/brand-parsinta.eps` PDF regression to inspect the page-invoked image XObject dictionary.
- Require Width=750 and Height=750 independently, in addition to DeviceGray and exactly 562,500 decoded samples.
- This prevents a transposed or otherwise misshaped image with the same total pixel count from satisfying the regression.

## Validation

The focused regression has not yet been run on this commit. Run:

```sh
go test ./render -run '^TestRenderBrandParsintaEPSPDFContainsDecodedImageSamples$' -count=1 -timeout=120s
```
