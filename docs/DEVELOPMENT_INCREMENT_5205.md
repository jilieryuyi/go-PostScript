## Increment 5205 — PDF stream-token chunk-boundary regression

- Added `TestPDFStreamKeywordAcrossSearchChunkBoundary` in `render/context_cancel_test.go`.
- The test builds a real one-page PDF, inserts a legal PDF comment between a content-stream dictionary and its `stream` keyword, and adjusts classic-xref offsets.
- The fixture positions the six-byte `stream` keyword across the validator's 64 KiB search-chunk boundary. It then runs full PDF resource-object validation, covering the overlap logic and syntax-position checks together rather than testing a detached byte-search helper.
- **Status: IMPLEMENTED; exact-revision Go validation pending.**
- **Validation:** gofmt, focused tests, full go test, and go vet were not run in this environment.
