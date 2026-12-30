# Development increment — byte-chunked chunky RGB 12-bit EOF

Date: 2026-12-30

## Root test-log review

The latest root `debug.log` records a successful fast-forward to `b0852b69` and a passing VM regression:

```text
go test ./vm -run '^TestColorImageOperatorPlanar12BitProcedureEOFBeforeFirstCompleteRowEachComponent$' -count=1 -timeout=60s
ok github.com/jilieryuyi/go-PostScript/vm 0.039s
exit 0
```

The log does not execute either pending cross-backend render regression from Increments 5450/5451. Neither is marked verified.

The next log attempted the prior planar VM test but package compilation failed before tests ran: the new chunky test duplicated an existing function name in `vm/graphics_operator_test.go`. The new three-pixel case was renamed uniquely; the existing one-pixel regression was retained.

## Change

Added `TestColorImageOperatorChunkedTwelveBitMultiPixelRowEOFPreservesSnapshotAndStacks` in `vm/colorimage_chunky_12bit_eof_test.go`.

The test exercises interleaved 12-bit RGB (`false 3 colorimage`) with a procedure returning exactly one byte per call. It supplies one complete 108-bit RGB scanline (three pixels, 14 bytes), then two bytes of the next scanline, and finally an empty string to signal EOF.

It verifies the retained red, green, and blue pixels, transparent incomplete row, image-operation snapshot, and restoration of operand, interpreter execution, and context execution stacks.

No production code changed.

## Validation

Pending local execution:

```sh
go test ./vm -run '^TestColorImageOperatorChunkedTwelveBitMultiPixelRowEOFPreservesSnapshotAndStacks
```

 -count=1 -timeout=60s
```


## Latest validation failure and correction

The latest root `debug.log` shows the uniquely named test compiled and ran, but surface pixel assertions failed. The image-operation snapshot assertions passed. The cause was coordinate orientation: the test uses a negative-Y image matrix, so source row 0 appears at raster surface row 1. Commit `03175cd9` corrects the surface row expectations while preserving source-order snapshot checks. Re-run the focused test; no passing result is claimed yet.

## Local VM validation

The latest root `debug.log` confirms `TestColorImageOperatorChunkedTwelveBitMultiPixelRowEOFPreservesSnapshotAndStacks` passed (`vm 8.182s`, exit 0). This validates the negative-Y surface coordinate correction, the retained complete RGB row, transparent partial row, image snapshot, and VM stack restoration. Cross-backend coverage remains pending.
