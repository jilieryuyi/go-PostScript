# Increment 1731 — Repeated Flush and partial shared-write recovery

## Scope
Cover two adjacent shared file-stream boundaries: repeated input Flush after EOF, and a partial shared write that appends bytes while returning a writer error after a previous EOF.

## Findings
- File.Flush records EOF and should not consult the host reader again on repeated calls.
- File.Write clears shared EOF when the writer reports a positive byte count, even if the same call also reports an error. The appended prefix must remain readable while the write error is propagated.

## Changes
- Added both regressions to the existing TestFileFlushChecksAccessAndPropagatesWriterErrors group in object/object_test.go.
- Repeated Flush test scripts a later unexpected read and asserts it remains untouched across three Flush calls.
- Partial shared-write test first reaches EOF, then writes a prefix with a non-nil error and verifies availability, prefix readability, and subsequent EOF.
- No production change and no new test file.

## Acceptance
- [x] Verify repeated input Flush is stable and does not read past EOF.
- [x] Verify positive partial shared write clears EOF despite returning its writer error.
- [x] Verify appended prefix is readable and EOF is observable again.
- [x] Keep tests in object/object_test.go.
- [ ] Run gofmt, focused/full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Monitor hosted CI and remediate failures.

## Status
Regression tests committed to main; formatting, execution, and CI validation pending.
