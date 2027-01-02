# Increment 5056 — PDF cancellation after the final zlib flush

## Problem

The compressed PDF stream helpers checked cancellation before calling `zlib.Writer.Close`, and the compressed-output destination was context-aware. However, a destination may accept the final zlib checksum bytes and cancel the context as part of that final write. In that case the destination write and `Close` can both return nil, and without another context check the renderer would still patch `/Length` and append `endstream` / `endobj` to an operation that had been canceled.

## Implementation

- Add a context check immediately after successful `compressor.Close()` in `writeCompressedPDFStreamObjectContext`.
- Add the same post-close check in `writeCompressedPDFStreamObjectFromWriterContext`.
- Return cancellation before patching the fixed-width `/Length` field or writing PDF stream/object terminators.

## Regression coverage

- Added `cancelAfterPDFZlibTrailerWriter`, which recognizes the final Adler-32 checksum bytes and cancels immediately after accepting them.
- Added `TestCompressedPDFStreamContextChecksCancellationAfterZlibClose`.
- Cover both the byte-slice helper and the callback/streaming helper.
- Assert `context.Canceled`, confirmation that the checksum was accepted, and absence of `endstream` / `endobj`.

## Validation

- The user reported `go test ./... -json -timeout=300s` passing on parent HEAD `330378541cd838661964dc1e1e424b30ab8ad3a1`; this verifies Increment 5055.
- Increment 5056 was committed after that report. No focused or full Go test run has been performed on this revision, so no test pass is claimed for it.
