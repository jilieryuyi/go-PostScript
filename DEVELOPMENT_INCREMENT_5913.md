# Increment 5913 — compare real EPS PNG output with its same-name reference

## Change

- Add an end-to-end PNG backend regression using `eps/icons/outline/brand-parsinta.eps` and its paired `brand-parsinta.png` reference.
- Decode both images, require compatible page aspect ratios, composite transparent pixels over white, normalize generated output to the reference grid with the existing exact-area grayscale resampler, and enforce mean absolute error <= 24/255.
- Keep the regression in the existing render reference test file; no new test file or production behavior change.

## Validation

**Local validation pending:**

```sh
go test ./render -run '^TestRenderBrandParsintaEPSPNGMatchesReference$' -count=1 -timeout=120s
```

The GitHub editing session cannot execute Go tests; no runtime pass is claimed.
