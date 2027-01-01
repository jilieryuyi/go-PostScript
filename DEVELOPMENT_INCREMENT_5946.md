# Increment 5946 — preserve full image geometry for partial data sources

## Debug evidence

The latest root `debug.log` shows `go test ./... -timeout=300s` failed in graphics, parser, render, and VM packages. The graphics/render failures exposed a common regression introduced by the Increment 5941 snapshot crop:

- `TestDrawPartialDeviceNImage12BitTruncatedFinalRow` expected the original 1×2 image geometry but received a 1×1 `ImageOperation.Pixels` buffer.
- A large set of chunky, planar, DeviceN, CMYK, and multiple-data-source SVG regressions expected the original image dimensions (including transparent missing rows), but SVG embedded only the complete-row crop.
- VM snapshot tests likewise expected full image geometry and received shortened bounds.
- Several PDF partial-image checks reported missing soft masks because cropping removed the transparent allocation rows instead of preserving their alpha.

## Change

- Removed the partial-row crop from `graphics.State.drawImageChannelsWithPartialData`.
- `ImageOperation.Pixels` again retains the declared image width and height. Rows without complete source data remain transparent in the RGBA snapshot.
- The raster paint loop still paints only complete rows and retains its last-row interpolation clamp, so missing storage does not erase destination pixels or blend into the final supplied row.
- Updated the focused cross-backend regression to require the SVG embedded PNG to preserve the full 1×2 source geometry and transparent missing row, and to require PDF to preserve the full image height plus an `/SMask` alpha resource. The `/Interpolate true` property remains required.

This restores the ImageOperation contract and keeps transparency explicit instead of changing the source image's geometry. A follow-up may refine vector-backend interpolation boundaries without truncating the immutable image snapshot.

## Validation

The current debug log predates this change and therefore cannot validate it. Run the focused graphics and render regressions after pulling:

```sh
go test ./graphics -run '^TestDrawPartialDeviceNImage12BitTruncatedFinalRow$' -count=1
go test ./render -run '^(TestRenderEPSImageType1PartialInterpolationKeepsLastCompleteRowOpaque|TestRenderEPSChunkyColorImage12BitProcedurePartialFinalRowAcrossBackends|TestRenderEPSPlanarColorImage12BitProcedurePartialFinalRowAcrossBackends|TestRenderEPSDeviceCMYK12BitProcedurePartialRowEOFAcrossBackends)$' -count=1 -timeout=120s
```

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**
