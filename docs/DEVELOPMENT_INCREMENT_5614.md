# Increment 5614 — ImageType 1 chunky 12-bit scanline padding

- Added a 3×2 odd-width DeviceRGB ImageType 1 direct-string fixture at 12 bits per component.
- Each scanline's four unused low-order bits are set without changing the nine RGB samples in that row.
- The regression checks decoded PNG and SVG pixels, JPEG RGB channel averages, and exact PDF DeviceRGB samples.
- Increment 5613's `colorimage` operator regression remains pending local validation; this increment extends the same invariant to the ImageType 1 dictionary path.
- Focused validation command:

```sh
go test ./render -run '^TestRenderEPS(ChunkyColorImage12BitIgnoresScanlinePaddingBitsAcrossBackends|ImageType1ChunkyColorImage12BitIgnoresScanlinePaddingBitsAcrossBackends)$' -count=1 -timeout=120s
```
