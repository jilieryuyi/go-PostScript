# Increment 5953 — cross-backend partial multi-pixel DeviceN image validation

## Goal

Extend the graphics-layer partial DeviceN row regression into a real EPS conversion test. The fixture contains a complete two-pixel, five-colorant 8-bit row followed by one byte of the next row. That fragment must not be decoded as a pixel or overwrite the missing-row area.

## Coverage

- PNG: verify output dimensions, the exact red and green complete-row pixels, and transparent missing-row pixels.
- JPEG: verify output dimensions, visible red/green paint, and white compositing where the incomplete row has no source pixels.
- SVG: decode the embedded PNG and verify its source dimensions, complete-row colors, and transparent missing row.
- PDF: inspect the decoded DeviceRGB image stream and its DeviceGray soft mask, accepting either permitted row order.
- Keep the regression in the existing consolidated DeviceN render test file.

## Validation

**IMPLEMENTED / LOCAL VALIDATION PENDING.** The GitHub editing session cannot execute Go commands. No passing result is claimed.

Run:

```sh
go test ./render -run '^TestRenderEPSPartialDeviceNMultiPixelRowAcrossBackends$' -count=1 -timeout=120s
```

After the focused test passes, update this increment and the project status/plan from the newly supplied repository-root `debug*.log`. Do not infer validation from earlier DeviceN tests.
