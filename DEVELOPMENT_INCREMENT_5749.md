# Increment 5749: isolate five-colorant 12-bit DeviceN chunk continuation

## Latest supplied test result

The repository-root `debug.log` at the supplied `main` revision records:

- `go test ./render -timeout=60s`: **failed**, exit status 1 (11.807s).
- The focused `TestRenderEPSCompleteDeviceNFiveColorant12BitMultiPixelChunkedRowsAcrossBackends` rerun: **failed**, exit status 1.
- The broader Render run also reports unrelated failures across PDF page selection/text/resource validation, SVG image matrices and clipping, PDF content validation, and EPS image rendering. These must remain separate issues rather than being attributed to this DeviceN case.

The log contains embedded non-UTF-8/binary data. Its readable fragments expose the DeviceN test's expected matrix but do not preserve the complete actual pixel matrix or reliably identify the failing backend. No conclusion about the exact bad pixel is recorded.

## Isolation test

Added `vm/devicen_five_colorant_12bit_chunks_test.go` with a VM-level ImageType 1 regression that reproduces the render fixture directly:

- Five ordered DeviceN colorants and a DeviceRGB TintTransform.
- A 3×2 image with 12-bit samples, 23 bytes per independently padded row.
- A procedure-backed DataSource returning one byte per invocation.
- Exact pixel assertions against the two alternating RGB rows, plus operand-stack cleanup.

This isolates VM continuation and DeviceN sample conversion from PNG/JPEG/SVG/PDF backend behavior. It is diagnostic coverage; it has not yet been executed locally, so validation remains pending.

## Focused validation

Run from the repository root:

```sh
go test ./vm -run '^TestDeviceNImageProcedureSourcePreservesFiveColorant12BitRowsAcrossSingleByteChunks$' -count=1 -timeout=120s
```

If this VM test passes while the Render regression fails, continue at the Render/backend boundary. If it fails, its pixel-coordinate assertion will isolate the VM/Graphics boundary before changing production code.
