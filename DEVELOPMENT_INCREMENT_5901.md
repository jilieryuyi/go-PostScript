# Increment 5901 — compare real EPS PDF raster with PNG reference

## Change

- Decode the same-name `eps/icons/outline/brand-parsinta.png` reference in the existing real EPS-to-PDF regression.
- Normalize the PDF's 750×750 DeviceGray image to the PNG reference dimensions by averaging source pixels within each reference-pixel footprint.
- Composite PNG transparency over white to match the EPS grayscale page background.
- Require mean absolute grayscale error no greater than 24/255, allowing resampling and antialiasing differences while rejecting major content divergence.

## Validation

The focused regression has not yet been run on this commit. Run:

```sh
go test ./render -run '^TestRenderBrandParsintaEPSPDFContainsDecodedImageSamples$' -count=1 -timeout=120s
```
