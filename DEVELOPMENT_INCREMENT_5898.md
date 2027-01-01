# Increment 5898 — verify real EPS raster samples in PDF output

## Change

- Add an end-to-end regression using the repository's real `eps/icons/outline/brand-parsinta.eps` raster-fallback fixture.
- Render the EPS through the public PDF backend, resolve the page's invoked image XObject, decode its Flate stream, and require a non-uniform DeviceGray sample plane.
- This closes a gap between synthetic PDF image/soft-mask tests and a real PostScript source that exercises the embedded raster-image path.

## Validation

The focused test has been added but has not been executed in this environment. Run the new real-fixture regression together with the exact soft-mask sample regression:

```sh
go test ./render -run '^(TestPDFPageImageObjectValidatesSoftMaskStream|TestRenderBrandParsintaEPSPDFContainsDecodedImageSamples)$' -count=1 -timeout=120s
```
