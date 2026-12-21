# Increment 1745 — shared partial-write error recovery

## Goal
Verify a shared ReadWrite endpoint remains usable after Write returns both an accepted prefix and a non-nil writer error. Once the caller handles the error and the endpoint recovers, retrying only the unwritten suffix must preserve byte order and avoid duplication.

## Tasks
- [ ] Add a regression beside the existing partial shared-write cases in object/object_test.go.
- [ ] Assert the initial Write returns the accepted count and the exact underlying error.
- [ ] Verify the accepted prefix is readable after the error.
- [ ] Clear the scripted endpoint error, retry only the suffix, and verify the exact combined sequence.
- [ ] Verify availability and EOF transitions after the retry.
- [ ] Run formatting, focused/full tests, race, configured fuzz, Vet, coverage gates; monitor CI and remediate evidenced failures.

## Constraints
- Directly on main; reuse partialWriteSharedStream and object/object_test.go.
- Do not add a test file; avoid production changes unless a regression demonstrates one is needed.

## Acceptance
A transient partial-write error does not poison the shared File state: the accepted prefix remains visible, the unwritten suffix can be retried, and the reader observes the expected bytes exactly once before EOF.
