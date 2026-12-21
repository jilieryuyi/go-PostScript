# Increment 1729 — Shared ReadWrite Flush drain semantics

## Scope
Lock down the interaction between output writes and input-side flushfile draining when a File uses the same endpoint for reading and writing.

## Findings
- File.Flush flushes an optional output flusher first, then drains the readable endpoint through EOF.
- Existing ReadWrite tests use distinct reader/writer endpoints. A shared bytes.Buffer endpoint has a materially different observable state because bytes written are also part of the input stream.

## Changes
- Added a subtest to the existing TestFileFlushChecksAccessAndPropagatesWriterErrors coverage in object/object_test.go.
- The regression writes to a shared bytes.Buffer, checks immediately available input, flushes, and verifies that both original input and newly appended output are drained, EOF is stable, and the file remains open.
- No production change and no new test file.

## Acceptance
- [x] Cover shared ReadWrite output append followed by input Flush drain.
- [x] Assert BytesAvailable before/after Flush, underlying buffer exhaustion, stable EOF, and non-closed file state.
- [x] Keep test colocated with existing File.Flush tests.
- [ ] Run gofmt, focused/full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Reconcile hosted CI runs and fix failures.

## Status
Regression committed to main; formatting, execution, and CI validation pending.
