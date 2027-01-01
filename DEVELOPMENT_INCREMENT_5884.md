# Increment 5884 — decode streamed EPS image payload in SVG

## Implementation

- Added a real-file regression for `eps/icons/outline/brand-parsinta.eps`.
- Rendered SVG is parsed with the existing nested-image XML test helper.
- Every embedded PNG data URI is base64-decoded and passed through the standard PNG decoder.
- Verified the decoded raster dimensions match the SVG image element and that the payload contains visible, non-uniform pixels.
- This checks actual usable image bytes rather than only an SVG wrapper, an image element, or a non-empty output file.

## Validation

Pending local execution:

```sh
go test ./render -run '^TestRenderEPSBrandParsintaSVGEmbedsDecodableImage$' -count=1 -timeout=120s
```

The latest root `debug.log` available at implementation time records a successful PDF page-selection Reader parity test, but does not contain results for Increment 5883 or this new regression. No pass is claimed for either pending test.

## Next

- Inspect the next root `debug*.log`.
- After this SVG payload test passes, add equivalent decoded PDF image-XObject sample validation against the same real EPS input.
- Continue prioritizing actual SVG/PDF payload fidelity over additional API parity-only cases.
