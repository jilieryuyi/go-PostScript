# Increment 5313 — verify incomplete 12-bit RGB image conversion across backends

Date: 2026-12-28

## Motivation

Increment 5312 added procedure-backed ImageType 1 early-EOF handling, and VM regressions already verify complete-row decoding for 12-bit DeviceGray, RGB, CMYK, and DeviceN. The remaining important integration check is that the public PS/EPS conversion entry points preserve those partial-image semantics in their actual encoded outputs.

## Implementation

- Add one EPS fixture with a procedure-backed 12-bit DeviceRGB image whose data source ends partway through the second scanline.
- Exercise PNG, JPEG, SVG, and PDF conversion entry points from the same source.
- Decode PNG and SVG's embedded PNG and assert that exactly the two complete first-row pixels remain opaque.
- Decode JPEG and assert its output dimensions.
- Verify PDF output is a PDF document and carries a soft mask for unavailable image pixels.

## Validation

- [ ] Run gofmt on render/render_test.go.
- [ ] Run go test ./render -run TestRenderEPSIncompleteTwelveBitRGBImagePreservesTransparencyAcrossBackends -count=1.
- [ ] Run go test ./render.
- [ ] Run go test ./... -json -timeout=300s and go vet ./... with Go 1.26.

**Status: TEST ADDED / LOCAL VALIDATION PENDING.** No local pass is claimed.
