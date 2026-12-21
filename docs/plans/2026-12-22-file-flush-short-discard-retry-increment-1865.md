# Increment 1865 — short buffered Discard without error remains retryable

## Goal
Cover the short-count branch of File.Flush's buffered-input discard: Discard consumes a positive prefix but returns no error. Flush must report io.ErrUnexpectedEOF without clearing wrapper pushback; a subsequent retry must finish draining the stream.

## Coverage
- Reuse the existing transientDiscardReader with discardErr left nil and a positive discardPartial.
- Add a subtest to the existing File Flush test group in object/object_test.go.
- Verify the short discard returns io.ErrUnexpectedEOF, the pushed-back byte survives and is delivered once, and retry Flush reaches stable EOF.
- No new test file or fixture.

## Progress
- [x] Add regression coverage in object/object_test.go.
- [ ] Run gofmt, focused/full tests, Race, configured Fuzz, Vet, coverage gates, and hosted CI; repair failures.

Status: regression coverage committed; validation pending.
