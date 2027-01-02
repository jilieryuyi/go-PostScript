# Increment 5618 PDF assertion follow-up

The corrected ImageType 1 matrix and format arguments allowed the truncation regression to execute. PNG, JPEG, and SVG assertions did not fail. PDF assertions exposed a test expectation mismatch for DeviceGray: the PDF backend preserves grayscale image XObjects as `/DeviceGray`, rather than expanding them to `/DeviceRGB`.

Updated the PDF assertion to inspect the native color space and compare one-byte grayscale samples for DeviceGray, while retaining three-byte RGB sample checks for DeviceRGB and DeviceCMYK conversion paths. This is a test-only correction; runtime behavior is unchanged.

Focused validation command:

```sh
go test ./render -run '^TestRenderEPS(PackedProcedureImageTruncationAcrossBackends|ImageType1ChunkyColorImage12Bit(ProcedureChunksPreserveScanlinePadding|IgnoresScanlinePaddingBitsAcrossBackends|ReverseDecodeAcrossBackends|ProcedureChunksReverseDecodeAcrossBackends|FractionalDecodeAcrossBackends))$' -count=1 -timeout=120s
```

The corrected assertion awaits local execution.
