# Increment 5914 — compare real EPS JPEG output with its same-name PNG reference

## Change

- Add an end-to-end JPEG backend regression for `eps/icons/outline/brand-parsinta.eps`.
- Render at JPEG quality 100, decode the output, composite both JPEG and PNG reference over white, and compare them on the same-name PNG reference grid using the existing exact-area grayscale resampler.
- Enforce mean absolute grayscale error <= 28/255 to allow for lossy JPEG encoding while rejecting blank, misplaced, or substantially divergent output.

## Validation

**Local validation pending:**

```sh
go test ./render -run '^TestRenderBrandParsintaEPSJPEGMatchesPNGReference$' -count=1 -timeout=120s
```

