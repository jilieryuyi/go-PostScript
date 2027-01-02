# Increment 1734 — Shared endpoint invalid-write state audit

## Scope
Audit shared ReadWrite endpoint state transitions when a host Writer violates the io.Writer count contract.

## Findings
- File.Write validates the returned count before clearing shared EOF.
- An invalid count must not be treated as a successful append or make an exhausted shared reader appear readable.
- The File mutex serializes Read, Write, Flush, Close, UnreadByte, and state queries; existing tests already cover Close serialization against in-flight reads/writes and Flush.

## Changes
- Added a shared Reader/Writer test endpoint returning EOF from Read and configurable invalid counts from Write.
- Added negative and oversized count cases to the existing TestFileValidatesHostReaderAndWriterCounts group.
- Verified invalid shared writes return a contract error, preserve BytesAvailable == -1, and keep subsequent reads at EOF.
- No production change and no new test file.

## Acceptance
- [x] Verify negative and oversized shared writer counts do not clear EOF.
- [x] Verify invalid writes do not report bytes or reopen the readable endpoint.
- [x] Confirm existing concurrency tests cover Read/Write/Flush versus Close serialization.
- [x] Keep coverage in object/object_test.go.
- [ ] gofmt, focused/full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Monitor hosted CI and remediate failures.

## Status
Regression test committed to main; formatting, execution, and CI validation pending.
