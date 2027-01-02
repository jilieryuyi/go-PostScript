# Development Increment 6006: compare filled EPS JPEG output with PNG references

## Goal
Exercise the JPEG backend against the same 27 real filled EPS sources already covered by PNG pixel-reference tests.

## Changes
- Add a consolidated JPEG-to-PNG reference regression for all 27 filled-icon EPS samples.
- Render JPEG at quality 100, compare output geometry, composite PNG transparency over white for grayscale comparison, and normalize to the reference pixel grid using the existing area-weighted resampler.
- Enforce a 28/255 mean absolute grayscale error ceiling; no production renderer behavior is changed.

## Validation
**Pending local validation.** Focused command:

```sh
go test ./render -run '^TestRenderFilledEPSJPEGMatchesPNGReferences$' -count=1 -timeout=180s
```
