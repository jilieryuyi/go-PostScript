# Increment 5572 — PDF ToUnicode focused tests pass; resume EPS procedure-image validation

Date: 2026-12-30

## Test-log result

The latest repository-root `debug.log` contains a successful pull followed by:

```text
go test ./render -run '^(TestPDFToUnicodeCMapSequencesHandlesEmptyMappings|TestPDFToUnicodeCMapSerializesTheFullByteDomain)$' -count=1 -timeout=60s
ok github.com/jilieryuyi/go-PostScript/render 2.355s
exit 0
```

Both pending PDF ToUnicode regressions from Increment 5570 are now verified on the updated checkout.

## EPS image-source inspection

Inspected the current VM image continuation and existing consolidated tests. `resumeImageSource` accumulates procedure-returned chunks; a zero-length chunk marks early EOF. Partial rendering is selected for early EOF, while planar RGB sources calculate the common complete-row count across component planes before interleaving.

The repository already contains broad VM and cross-backend tests for packed samples, multiple data sources, partial rows, and empty initial chunks. Therefore this increment does not introduce a duplicate test or alter production behavior without a current reproducible failure.

## Next action

Run the existing cross-backend ImageType 1 planar procedure-plane EOF regression on current `main`:

```bash
go test ./render -run '^TestRenderEPSImageType1MultipleDataSources12BitProcedurePlaneEOFAcrossBackends$' -count=1 -timeout=120s
```

If it fails, use the concrete assertion to fix the VM continuation/render boundary. If it passes, continue isolating the earlier VM execution-budget, planar premature-EOF, and DeviceN setup failures. This focused PDF pass does not imply the full suite is green.
