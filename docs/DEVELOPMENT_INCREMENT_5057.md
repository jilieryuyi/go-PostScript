# Increment 5057 — cancellation-aware PDF resource equality

## Problem

PDF image and SoftMask deduplication used `bytes.Equal` on complete sample planes. For large images, a digest match followed by a full payload comparison could occupy a long uninterruptible interval, even when the render Context had been canceled. The surrounding loops checked cancellation between candidates, but not during the potentially large byte comparison itself.

## Implementation

- Added `pdfResourceBytesEqualContext`, which compares equal-length byte slices in 32 KiB chunks and checks the supplied Context before each chunk.
- Added Context-aware image equality for RGB/Gray samples and alpha samples.
- Added Context-aware SoftMask equality.
- Routed primary image reuse, image digest-collision comparisons, primary SoftMask reuse, and SoftMask collision lookup through the Context-aware helpers.
- Kept the existing context-free helper signatures as wrappers for existing callers and tests.

## Regression coverage

- Added `TestPDFResourcePayloadComparisonsObserveContextCancellation`.
- Uses multi-chunk payloads and a deterministic Context that cancels on the first comparison check.
- Verifies both image and SoftMask comparisons return `context.Canceled` rather than reporting equality.

## Validation

- The user reported `go test ./... -json -timeout=300s` passing on parent HEAD `519533494b4bc699357eab85f5ff9d10d73192f1`; this verifies Increment 5056.
- Increment 5057 was committed after that report. No focused or full Go test run has been performed on this revision.
