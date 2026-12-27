# Increment 5059 — cancellation-aware PDF font ToUnicode hashing

## Problem

Increment 5058 made exact ToUnicode payload comparisons cancellable, but the font-sharing lookup still computed each payload's SHA-256 bucket key with `sha256.Sum256`. That helper scans the entire byte slice without observing the render Context. A large CMap could therefore delay cancellation before the cancellable lookup comparisons were reached.

## Implementation

- Added `pdfResourceDigestContext` to compute SHA-256 in 32 KiB chunks.
- Check the Context before hashing, between chunks, and after the final chunk.
- Replaced the font ToUnicode `sha256.Sum256` call in PDF resource collection with the Context-aware helper.
- Return an operation-specific wrapped error when digest generation is canceled.

## Regression coverage

- Added `TestPDFResourceDigestContextObservesCancellation`.
- Verify cancellation during a multi-chunk payload digest.
- Verify the completed digest exactly matches `sha256.Sum256` for the same payload.

## Validation

- The user reported `go test ./... -json -timeout=300s` passing on parent HEAD `ab1b4bd6172421f1348eeee3df13d1f852b649cb`; this verifies Increment 5058.
- Increment 5059 was committed after that report. No focused or full Go test run has been performed on this revision.
