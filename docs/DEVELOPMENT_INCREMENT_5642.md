# Development Increment 5642

## Accept active Separation color-space arrays in ImageType 1

The latest root `debug.log` showed both Separation interpolation integration tests failing in `operatorImageDictionary` with `unsupported image color-space array`. Both direct string and procedure-backed data sources failed before image decoding.

The VM now accepts an explicit four-element `/Separation` image color-space array only when its colorant, alternate device space, and restricted TintTransform program match the active Separation descriptor. It adapts the validated single-tint transform to the existing DeviceN image conversion pipeline, preserving the existing Decode, interpolation, and deferred procedure-source handling.

This is a production VM fix. The post-fix focused render tests have not yet been run locally.

Focused validation command:

```bash
go test ./render -run '^(TestRenderEPSImageType1SeparationInterpolateAcrossBackends|TestRenderEPSImageType1SeparationInterpolateProcedureSourceAcrossBackends)$' -count=1 -timeout=120s
```
