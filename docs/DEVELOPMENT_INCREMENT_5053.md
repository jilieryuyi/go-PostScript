# Increment 5053 — SVG context writer byte-count validation

## Problem

svgContextWriter delegated Write and WriteString results directly to the destination. A broken destination could report a negative count, a count larger than the input, or a short count with a nil error. Passing those results through the base64/SVG streaming stack violates the io.Writer contract and can make output accounting unreliable.

## Implementation

- Validate the byte count returned by the underlying io.Writer and io.StringWriter.
- Return io.ErrShortWrite for negative or oversized counts.
- Return io.ErrShortWrite for a short count when the destination supplied no error, while preserving the accepted byte count.
- Preserve destination errors for otherwise valid byte counts.

## Tests

- Added TestSVGContextWriterRejectsInvalidByteCounts to the existing render/render_test.go file.
- Exercise both Write and WriteString paths for negative, oversized, and short-with-nil-error counts.
- Assert io.ErrShortWrite and the normalized byte count.

## Validation

- The user reported go test ./... -json -timeout=300s passing on parent HEAD 0f8f120d1b196a5f75c3e47cbac5e0a9abd8f335.
- Increment 5053 was committed after that report. The focused and full Go test suites have not been run on this revision; no test pass is claimed for this commit.
