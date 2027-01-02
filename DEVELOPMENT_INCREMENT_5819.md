# Development Increment 5819: defer affine stroke clipping until coverage hits

## Findings from the latest root debug.log

The tester checked out commit `9d9997cff21384bab4de5dc09aa8cec479ca7add` and ran `go test ./... -timeout=300s`.

- `graphics` passed in 6.562s.
- `parser` failed because four checked-in PostScript fixture byte sizes/blob IDs differ from the corpus manifest.
- `render` failed numerous PDF/image/vector regressions and timed out after 304.333s in `TestRenderEPSRepositoryCorpusOutlineIconPNGReferences`, with the active stack in `drawSegmentAffine` → `clipContainsPaths`.
- `vm` failed multiple image procedure-data-source, execution-budget, DeviceN, and color conversion assertions.
- This is a broad failing suite; it does not validate the currentfile/ASCII85 implementation, which remains unimplemented.

## Change

In `graphics.State.drawSegmentAffine`, the raster loop previously evaluated the active clip path for every pixel in the affine stroke's conservative bounding rectangle, before checking whether the pixel was covered by the stroke.

Move clipping evaluation to the actual paint points in each cap/coverage branch. Pixels rejected by the stroke geometry no longer traverse clip contours. The stroke geometry calculations, clip predicate, winding/even-odd semantics, and boundary behavior are unchanged.

## Validation

Not run in the authoring environment. The source change is committed, but its correctness and performance effect remain unverified.

Run the focused affine-stroke and clipping regressions:

```sh
go test ./graphics -run '^(TestRasterAffineStrokeMatchesInverseMappedCoverage|TestAffineSubpixelStrokePreservesSquareCapLength|TestRasterAffineStrokeJoinsRespectDeviceSpaceClip|TestClipContainsPathsBoundsPreserveExactWindingResults)$' -count=1
```

Then rerun the isolated real-input outline PNG corpus to measure the timeout hotspot:

```sh
go test ./render -run '^TestRenderEPSRepositoryCorpusOutlineIconPNGReferences$' -count=1 -v -timeout=600s
```

## Remaining priorities

1. Verify this clipping-call-order optimization with the focused Graphics tests and isolated outline PNG corpus.
2. Continue investigating the independent `brand-parsinta.eps` `currentfile /ASCII85Decode filter` runtime input-stream defect. Do not weaken hexadecimal-string validation or skip the real sample.
3. Triage the parser fixture-manifest mismatch and the failing Render/VM tests separately; do not treat the complete-suite failure as one root cause.


## Validation update (2027-01-01)

The latest root `debug.log` confirms the focused Graphics regression command completed successfully:

```
go test ./graphics -run '^(TestRasterAffineStrokeMatchesInverseMappedCoverage|TestAffineSubpixelStrokePreservesSquareCapLength|TestRasterAffineStrokeJoinsRespectDeviceSpaceClip|TestClipContainsPathsBoundsPreserveExactWindingResults)$' -count=1 -timeout=60s
ok github.com/jilieryuyi/go-PostScript/graphics 2.997s
exit 0
```

This verifies the selected affine coverage, cap, join/clip, and winding-bound regressions. It does not yet establish a corpus performance improvement. The next required measurement is the isolated real-EPS outline PNG corpus command below.
