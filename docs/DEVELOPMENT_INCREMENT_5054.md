# Increment 5054 — PDF context-writer short-write classification

## Problem

`pdfContextWriter.Write` already rejected invalid destination byte counts, but its diagnostic error was not classifiable with `errors.Is(err, io.ErrShortWrite)`. Callers and tests should be able to recognize writer-contract failures consistently, including negative and oversized counts. The ordinary short-count-with-nil-error case should retain the standard classification too.

## Implementation

- Wrap invalid negative and oversized destination counts with `io.ErrShortWrite` while preserving the returned-count details.
- Add an explicit regression for a short write with no accompanying error.
- Keep the existing bounded-write and cancellation behavior unchanged.

## Tests

- Updated `TestPDFContextWriterRejectsInvalidWriteCounts` to check `errors.Is(err, io.ErrShortWrite)` for both invalid count classes.
- Added `TestPDFContextWriterRejectsShortWriteWithoutError` and verified the accepted byte count is retained.

## Validation

- The user reported `go test ./... -json -timeout=300s` passing on parent HEAD `ffba7ead93d557793bc8cb9873123a6f5f42a54f`; this validates Increment 5053.
- Increment 5054 was committed after that report. No focused or full Go test run has been performed on this revision, so no test pass is claimed for it.
