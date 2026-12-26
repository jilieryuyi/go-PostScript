# Development increment 4281 — large translucent PDF raster benchmark

## Scope

This increment extends the existing PDF serializer performance coverage without changing production serialization behavior.

## Work

- Reviewed the existing four-page 1024×1024 raster PDF benchmark: it compares repeated and unique opaque page payloads.
- Added a corresponding large translucent workload with per-pixel alpha variation and premultiplied RGB channels.
- The benchmark compares repeated pages, which should reuse the image/soft-mask resource pair, against unique pages, which require separate resource pairs.
- Reports Go allocations, input throughput, and resulting PDF bytes per operation.

## Validation

The user reported that go test ./... -json -timeout=300s passed after the preceding increment. The new benchmark itself has not been executed because the connected GitHub editing environment does not expose a Go runtime.

Run:

    gofmt -w render/render_test.go
    go test ./render -run '^$' -bench '^BenchmarkBuildRasterPagesPDFLargeTranslucentPages$' -benchmem -count=3
    go test ./... -json -timeout=300s

## Next

Use measured allocation and runtime profiles to determine whether PDF image sample conversion or compressed stream construction causes avoidable peak memory. Do not change serializer behavior without measurements and regression coverage.
## Increment 4282 — scanline-streamed raster serialization

The PDF raster serializer now converts and compresses one scanline at a time. RGB bytes are converted from premultiplied RGBA to the same NRGBA samples as before and written directly to the Flate stream. Alpha bytes are streamed in a second pass to the soft-mask stream. This avoids retaining full-page RGB and alpha staging buffers simultaneously.

Image resource hashing and page-level resource reuse are unchanged. A regression test decompresses both streams and compares them byte-for-byte against the existing reference sample conversion, including a non-zero image origin.

The change is not yet locally validated. Run:

    gofmt -w render/pdf.go render/render_test.go
    go test ./render -run 'TestWriteCompressedPDFRasterStreamsMatchPixelSamples|TestBuildRasterPagesPDF' -count=1
    go test ./render -run '^$' -bench '^BenchmarkBuildRasterPagesPDFLargeTranslucentPages$' -benchmem -count=3
    go test ./... -json -timeout=300s


## Increment 4283 — direct integer RGBA unpremultiplication

Removed repeated color-model interface conversions from the PDF raster digest and scanline serialization loops. The new helper implements the standard library's exact integer arithmetic, including alpha-zero and fully opaque cases. A regression test covers all 256 alpha values crossed with 256 sample values while varying the three color channels independently.

The arithmetic was independently checked using Go 1.23.2 against `color.NRGBAModel.Convert` for all 65,536 combinations. This check does not replace running the repository's tests. The user's full-suite pass applies to the previous increment, not this change.

Recommended validation:

    gofmt -w render/pdf.go render/render_test.go
    go test ./render -run 'TestPDFUnpremultiplyRGBAExactlyMatchesColorModel|TestWriteCompressedPDFRasterStreamsMatchPixelSamples|TestBuildRasterPagesPDF' -count=1
    go test ./render -run '^$' -bench '^BenchmarkBuildRasterPagesPDFLargeTranslucentPages$' -benchmem -count=3
    go test ./... -json -timeout=300s


## Increment 4284 — conversion microbenchmark

Added a focused benchmark comparing direct integer RGBA unpremultiplication with Go's standard color-model conversion over the same 65,536 RGBA combinations. It reports allocations and throughput for both implementations. This is measurement infrastructure only; no production code changed.

The user reported the full test suite passed after Increment 4283. The new benchmark is not yet executed. Run:

    go test ./render -run '^$' -bench '^BenchmarkPDFRasterRGBAUnpremultiplication$' -benchmem -count=3
    go test ./render -run '^$' -bench '^BenchmarkBuildRasterPagesPDFLargeTranslucentPages$' -benchmem -count=3
    go test ./... -json -timeout=300s


## Increment 4285 — PDF object validation benchmark

Added `BenchmarkPDFRasterObjectValidation` using a four-page 512×512 translucent PDF. It separately measures object extents, indirect references, xref verification, and the combined extent/reference checks. PDF generation and benchmark fixture parsing happen before the timer starts. No production code changed.

The user reported the full suite passed after Increment 4284. The benchmark has not yet been run. Suggested commands:

    go test ./render -run '^$' -bench '^BenchmarkPDFRasterObjectValidation$' -benchmem -count=3
    go test ./... -json -timeout=300s


## Increment 4286 — in-place PDF xref validation

Replaced the expected-table `bytes.Buffer` construction in `validatePDFCrossReference` with direct sequential comparisons against the existing serialized xref bytes. Numeric values use a reusable fixed-size local buffer, avoiding a second full xref-table copy and per-entry formatting calls. Added regression cases for malformed padding, generation numbers, trailing data, negative offsets, and over-width offsets.

The user reported the full test suite passed after Increment 4285. This increment has not yet been run locally. Suggested verification:

    gofmt -w render/pdf.go render/render_test.go
    go test ./render -run '^TestValidatePDFCrossReference$' -count=1
    go test ./render -run '^$' -bench '^BenchmarkPDFRasterObjectValidation$' -benchmem -count=3
    go test ./... -json -timeout=300s


## Increment 4287 — reduce PDF reference-token allocations

The reference validator now stores token spans as byte slices into the PDF output instead of allocating a string copy for every token. Keyword and `R` marker comparisons use byte equality; integer conversion is deferred until a candidate indirect-reference triple is found. Existing parser behavior for literal strings, comments, names, hex strings, dictionaries, and stream payloads is preserved.

The user reported the full test suite passed after Increment 4286. This increment has not been run locally. Suggested verification:

    gofmt -w render/pdf.go
    go test ./render -run '^TestValidatePDFObjectReferences$' -count=1
    go test ./render -run '^$' -bench '^BenchmarkPDFRasterObjectValidation$' -benchmem -count=3
    go test ./... -json -timeout=300s


## Increment 4288 — rolling PDF reference token window

Replaced the per-object `[][]byte` token collection and its subsequent triple scan with a fixed three-token sliding window. Each newly scanned token advances the window; when the newest token is the standalone `R` marker, the preceding two spans are parsed as the object number and generation. This preserves the existing lexical skipping rules while removing the token-slice allocation and the second token traversal. Added a regression case in which the reference follows more than three ordinary tokens to exercise window advancement.

The user reported the full test suite passed after Increment 4287. This increment has not been run locally. Suggested verification:

    gofmt -w render/pdf.go render/render_test.go
    go test ./render -run '^TestValidatePDFObjectReferences$' -count=1
    go test ./render -run '^$' -bench '^BenchmarkPDFRasterObjectValidation$' -benchmem -count=3
    go test ./... -json -timeout=300s

## Increment 4289 — compact PDF object reference graph

Replaced the map-of-slices reference graph with a flat `[]int` containing all outgoing references and per-object start/end indices. Replaced the reachability map with a `[]bool` indexed by object number. The traversal remains iterative and marks an object before following its outgoing edges, preserving support for shared references and cycles. Added a regression fixture where the catalog reaches two objects that share an edge and form a cycle.

The user reported the full suite passed after Increment 4288. This increment has not been run locally. Suggested verification:

    gofmt -w render/pdf.go render/render_test.go
    go test ./render -run '^TestValidatePDFObjectReferences$' -count=1
    go test ./render -run '^$' -bench '^BenchmarkPDFRasterObjectValidation$' -benchmem -count=3
    go test ./... -json -timeout=300s
