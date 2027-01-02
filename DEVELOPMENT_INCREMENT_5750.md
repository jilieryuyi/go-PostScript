# Increment 5750: correct five-colorant 12-bit chunk fixtures

## Supplied test evidence

The latest root `debug.log` records that both the Render multi-pixel DeviceN test and the new VM isolation test fail with the same deterministic red/green inversion. The VM test reports the decoded image snapshot itself, proving the discrepancy exists before the PNG/JPEG/SVG/PDF output backends.

## Root cause: malformed expected source bytes

Compared the procedure's one-byte chunks against the packed samples constructed by the existing Graphics regression test. For a 3×2 image with five 12-bit colorants, each row occupies 23 bytes (180 sample bits plus four row-padding bits). The TintTransform uses the fifth, Orange component to select red or green.

The fixture bytes in both VM and Render tests placed the three nonzero Orange samples at byte offsets 13–14, 29–30, and 44–45. Those offsets encode red at pixel (1,0), then (0,1) and (2,1), which is exactly the inverse of the asserted red/green pattern. The correct packed offsets for the asserted pattern are 6–7, 21–22, and 36–37. The Graphics-level test already constructs this expected pattern bit-by-bit and passes its own assertions; no production decoder change is justified by the supplied evidence.

## Changes

- Corrected the 46-byte VM fixture to encode the expected red/green samples at the proper fifth-component bit offsets while preserving one-byte DataSource chunks.
- Corrected the matching Render multi-pixel fixture to use the same packed source.
- Corrected the Render truncated-row fixture: it now contains the complete intended first 23-byte scanline followed by four bytes of a partial second row. This keeps the EOF test focused on discarding the partial row rather than accidentally supplying a different complete-row color pattern.
- No production code changed.

## Validation

The supplied failing run predates these fixture corrections. The current environment did not execute Go tests, so the corrections are committed but not yet verified. Run the focused VM and Render regressions:

```sh
go test ./vm ./render -run '^(TestDeviceNImageProcedureSourcePreservesFiveColorant12BitRowsAcrossSingleByteChunks|TestRenderEPSCompleteDeviceNFiveColorant12BitMultiPixelChunkedRowsAcrossBackends|TestRenderEPSCompleteDeviceNFiveColorant12BitMultiPixelChunkedTruncatedRowAcrossBackends)$' -count=1 -timeout=120s
```

Do not interpret the previous failures as failures of the production row-alignment implementation: their fixture data contradicted their expected pixels. Revisit production code only if the corrected fixtures still fail.
