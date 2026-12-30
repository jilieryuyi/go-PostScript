# Increment 5658 — image-local low-bit DeviceN partial-row EOF

## Latest local log review (2026-12-31)

- The supplied root `debug.log` fast-forwards the user's checkout to `26a8b3f26`.
- Increment 5657 is verified by the exact focused command:
  `go test ./render -run '^TestRenderEPSImageLocalDeviceNLowBitChunkedRowsAcrossBackends$' -count=1 -timeout=120s`
  Result: `ok github.com/jilieryuyi/go-PostScript/render 2.226s` (exit 0).
- The supplied log does not run Increment 5658. Its earlier recorded 0.150s result is historical and is not a fresh validation of the current test revision.

## Increment 5658 coverage and follow-up

- `TestRenderEPSImageLocalDeviceNLowBitPartialRowEOFAcrossBackends` covers 1-, 2-, 4-, 8-, and 12-bit image-local DeviceN procedure DataSources.
- The packed streams contain two complete rows and one byte of an incomplete third row; an additional immediate-empty DataSource case checks that later chunks cannot revive a source after an empty first return.
- PNG and SVG embedded PNG assertions verify opaque complete rows and transparent incomplete rows. PDF checks DeviceRGB samples and soft-mask alpha.
- Strengthened JPEG validation to check white compositing independently on each scanline, rather than only comparing aggregate channel totals. This prevents a misplaced opaque/white row from cancelling out in the aggregate.
- Follow-up test commit: `aadecaeb173c2c2deeeaf404389d682bdd8de729`.
- **Current status: implementation and regression committed; fresh local validation pending.**

## Focused validation

```sh
go test ./render -run '^TestRenderEPSImageLocalDeviceNLowBitPartialRowEOFAcrossBackends$' -count=1 -timeout=120s
```

After this passes, continue with adjacent image-local DeviceN packed-row boundaries; do not infer validation from older log entries.
