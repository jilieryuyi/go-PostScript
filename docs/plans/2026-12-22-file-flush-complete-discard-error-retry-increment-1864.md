# Increment 1864 — complete buffered Discard with error remains retryable

## Goal
Cover the companion boundary to Increment 1863: a buffered reader's Discard consumes the entire currently buffered prefix and nevertheless returns an error. Flush must propagate that error without dropping wrapper pushback or claiming EOF; a subsequent Flush must finish draining the underlying stream.

## Coverage
- Reuse the opt-in partial-discard mode on the existing transientDiscardReader fixture.
- Add a subtest to the existing File Flush test group in object/object_test.go.
- First Flush consumes the complete prefetched buffer and returns a sentinel error.
- Verify the wrapper pushback remains readable exactly once even though the underlying buffer is empty.
- Retry Flush; verify it observes the underlying EOF, clears wrapper input state, and returns stable EOF on subsequent Read.
- No new test file or fixture.

## Progress
- [x] Add regression test in object/object_test.go.
- [ ] Run gofmt, focused/full tests, Race, configured Fuzz, Vet, coverage gates, and hosted CI; repair failures.

## Validation status
- Go CI #5260 (`50863459327`) covers regression commit `bac61b5f`; its `test` job is queued with no executed steps. Earlier #5259, #5258, #5257, #5256, #5253, #5252, and #5250 are also queued with no executed steps.
- The last local GitHub network attempt failed because github.com DNS could not be resolved; gofmt and Go tests therefore remain unrun. No pass is claimed.

Status: regression coverage committed; validation pending.

Status: regression coverage committed; validation pending.
