# Increment 5940 — preserve complete rows during partial-image interpolation

## Change

- Fix partial ImageType 1 rendering when `/Interpolate true` and a procedure-backed source reaches EOF after one or more complete rows.
- Clamp the interpolation sample coordinate to the center of the last available row. This prevents transparent allocation padding for missing rows from being blended into the final complete row.
- Add a regression that scales a one-row RGB payload across two device rows, then verifies the complete row remains fully opaque while the unavailable row remains transparent.

## Validation

- The preceding root `debug.log` confirms Increment 5939's mixed file/procedure/string planar-source VM regression passed (2.993s).
- **Implementation committed; local validation pending.** The GitHub editing environment cannot execute Go tests.
- Focused command:

```sh
go test ./render -run '^TestRenderEPSImageType1PartialInterpolationKeepsLastCompleteRowOpaque$' -count=1
```
