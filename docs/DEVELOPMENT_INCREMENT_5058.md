# Increment 5058 — cancellation-aware PDF font and CMap deduplication

## Problem

Increment 5057 made image and SoftMask payload equality cancellable, but two font-resource deduplication paths still compared complete ToUnicode payloads with a single `bytes.Equal` call:

- Cross-page shared-font lookup, where a matching serialization key and digest still require exact CMap payload equality.
- Independent ToUnicode CMap stream-object reuse across otherwise distinct font dictionaries.

Large CMaps could therefore delay cancellation while resource collection was comparing candidate payloads.

## Implementation

- Reuse `pdfResourceBytesEqualContext` for shared-font ToUnicode equality checks.
- Reuse it for standalone ToUnicode CMap object deduplication.
- Propagate comparison cancellation immediately, adding distinct operation context to each error.
- Keep digest buckets as lookup accelerators only; exact payload comparison remains the equality proof.

## Regression coverage

The shared comparator's multi-chunk cancellation behavior is covered by Increment 5057's `TestPDFResourcePayloadComparisonsObserveContextCancellation`. This increment wires both font/CMap paths to that already-tested helper rather than adding a duplicate test for identical chunk-comparison behavior.

## Validation

- The user reported `go test ./... -json -timeout=300s` passing on parent HEAD `f27ba0e8c234eff714508824cc3796eaf3ea7738`; this verifies Increment 5057.
- Increment 5058 was committed after that report. No focused or full Go test run has been performed on this revision.
