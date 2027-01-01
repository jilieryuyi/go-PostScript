# Increment 5922 — reject truncated planar procedure image planes

## Latest test-log findings

- The root `debug.log` still reports parser manifest byte-count and Git blob SHA mismatches for four fixtures. The committed `.gitattributes` rule is present, but the already-populated Windows working tree has not been refreshed using the new attributes. This is not yet verified as fixed.
- The EPS/PNG header-coverage test printed its decode and close markers for the corpus entries; no PNG header close stall was reproduced.
- The full `go test ./...` run timed out after 300 seconds inside the separate `TestRenderEPSRepositoryCorpusOutlineIconPNGReferences/device-desktop` subtest, with the stack in `os.ReadFile` of a PNG reference.
- The isolated outline-icon reference test passed in 406.624 seconds. This is evidence of a test exceeding the full-suite timeout budget, not evidence that the header scan hangs.
- VM tests reported that planar procedure-backed colorimage sources ending before their complete planes returned nil instead of `ErrRangeCheck`.

## Code change

In `vm/graphics_operator.go`, `resumeImageSource` now rejects an early-empty planar component procedure immediately with `ErrRangeCheck`. Planar channels have independently byte-aligned rows, so silently passing incomplete planes to the partial chunky-image renderer could create invalid interleaved pixels. The error occurs before plane interleaving and drawing.

## Validation

Pending user-side focused test:

```sh
go test ./vm -run '^(TestColorImageOperatorPlanarProcedureSourcesRejectPrematureEnd|TestColorImageOperatorPlanarProcedureSourcesDiscardPartialPlaneOnPrematureEnd|TestColorImageOperatorPlanarProcedureSubBytePartialPlanePrematureEndRestoresStacks|TestColorImageOperatorPlanarProcedureSubBytePartialPlanePrematureEndInLaterComponentsRestoresStacks|TestColorImageOperatorPlanarProcedureSubByteMultipleChunksPrematureEndRestoresStacks)$' -count=1
```

No local Go execution environment is available through the GitHub repository connector, so this change is not claimed as locally tested.
