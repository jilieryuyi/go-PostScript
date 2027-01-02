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

## Validation status
- Go CI #5261 (`50863828867`) covers regression commit `faf5f5d7`; its `test` job is queued with no executed steps. Earlier #5260, #5259, #5258, #5257, #5256, #5253, #5252, and #5250 are also queued with no executed steps.
- Local Go validation remains blocked by the previously observed inability to resolve github.com; gofmt and tests have not been run. No pass is claimed.

Status: regression coverage committed; validation pending.

Status: regression coverage committed; validation pending.
