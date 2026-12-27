# Increment 5055 — PDF compressed-output cancellation

## Problem

`writeCompressedPDFStreamObjectContext` checked cancellation while feeding sample bytes to zlib, and checked again before closing the compressor. However, unlike the writer-callback variant, its zlib writer wrote directly to the PDF output. If cancellation occurred after one compressed-output write, subsequent compressed bytes and close-time output could continue because the destination itself was not context-aware.

## Implementation

- Wrap the destination passed to `zlib.NewWriter` in `pdfContextWriter`.
- Keep the existing context-aware sample-input wrapper and pre-close cancellation check.
- This makes compressed output writes and zlib finalization honor cancellation and the PDF context writer's bounded-write contract.

## Regression test

- Added `TestWriteCompressedPDFStreamObjectContextStopsDuringCompressedOutput`.
- Generate a deterministic 2 MiB poorly compressible sample.
- Use a PDF output writer that starts observing writes at the stream boundary and cancels after the first compressed-output write.
- Assert `context.Canceled`, exactly one accepted compressed-output write, and no `endstream` or `endobj` terminator.

## Validation

- The user reported `go test ./... -json -timeout=300s` passing on parent HEAD `ae306a7712058629eeae46c0fa68e7de62fac69e`; this verifies Increment 5054.
- Increment 5055 was committed after that report. No focused or full Go test run has been performed on this revision, so no test pass is claimed for it.
