# Development Increment 5643

## Parse self-contained Separation image color spaces

The latest root `debug.log` showed both Separation ImageType 1 integration tests failing because the parser required an active graphics-state Separation color space. The EPS image dictionaries contain their own explicit `/ColorSpace [/Separation ...]` arrays and do not call `setcolorspace` first.

The VM now parses and validates the explicit colorant, alternate device space, and bounded TintTransform directly from the image dictionary. It builds the single-channel image conversion descriptor from that definition without depending on or mutating the current graphics-state color space.

The test fixtures now use `{ dup dup }`, a transform in the VM's supported restricted arithmetic subset; the original `roll` operator is not part of that subset.

Post-fix local test results are pending.

Focused validation:

```bash
go test ./render -run '^(TestRenderEPSImageType1SeparationInterpolateAcrossBackends|TestRenderEPSImageType1SeparationInterpolateProcedureSourceAcrossBackends)$' -count=1 -timeout=120s
```
