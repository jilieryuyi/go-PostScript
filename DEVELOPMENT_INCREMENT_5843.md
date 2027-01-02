# Increment 5843 — validate streamed EPS across raster, SVG and PDF backends

## Latest test evidence

- The latest root `debug.log` shows all focused regressions passing: dictionary literal evaluation, lazy FlateDecode reads, both `status` tests, and the real `brand-parsinta.eps` PNG render.
- The EPS corpus contains same-named `.png`, `.svg`, and `.pdf` reference outputs alongside `brand-parsinta.eps`.

## Changes

- Extended the existing real-sample integration test to render the same streamed EPS through SVG and PDF backends.
- Parse both generated SVG and the same-named reference SVG, and validate PDF signatures for both generated and reference PDF files.
- Decode the same-named reference PNG and compare its page aspect ratio with the rendered PNG; the reference uses a different raster resolution, so exact dimensions are not required.
- Preserve the existing rendered-PNG painted-pixel threshold.

## Validation

Local validation pending. Run only the focused real EPS integration test in the render package.
