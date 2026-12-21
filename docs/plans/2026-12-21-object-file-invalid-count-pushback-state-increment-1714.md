# Increment 1714 — invalid reader count preserves pushback state

## Goal
Strengthen recovery coverage when an underlying reader violates io.Reader's count contract while File.Read is combining a pushed-back byte with a larger read.

## Scope
- Extend the existing "pending byte is restored after invalid reader count" subtest in object/object_test.go.
- After the invalid count is rejected, assert BytesAvailable reports the restored pushed-back byte.
- Assert UnreadByte cannot create a second pending byte.
- Retain the existing recovery assertion that the original byte is readable after the underlying reader resumes valid behavior.

## Acceptance
- [x] Cover availability after invalid post-pushback reader count.
- [x] Assert duplicate UnreadByte is rejected while the restored byte is pending.
- [x] Assert the restored byte remains readable after the reader resumes.
- [x] Reuse existing TestFileValidatesHostReaderAndWriterCounts; no new test file.
- [ ] gofmt and focused tests pass.
- [ ] Full Go tests, race, configured fuzz, Vet, and Lexer/Parser acceptance pass.
- [ ] Hosted CI reconciled; fix any evidenced failures.

## Status
Regression coverage extended and committed; validation pending.
