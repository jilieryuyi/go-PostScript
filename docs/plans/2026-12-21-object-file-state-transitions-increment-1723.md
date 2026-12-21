# Increment 1723 — Shared File state-transition regression coverage

## Scope
Exercise adjacent Read, UnreadByte, Write, EOF, and BytesAvailable transitions on a shared ReadWrite endpoint.

## Changes
- Added a regression proving pending pushback remains ahead of bytes appended through the shared writer.
- Added a regression proving a zero-byte write does not clear an already observed EOF.
- Kept tests in object/object_test.go; no new test file.
- No production change was indicated by this audit.

## Acceptance
- [x] Cover pushback plus shared-endpoint append ordering.
- [x] Cover zero-byte write preserving stable EOF.
- [x] Keep the shared File tests together.
- [ ] gofmt and focused/full tests, race, configured fuzz, Vet, and Lexer/Parser acceptance.
- [ ] Hosted CI reconciliation and fixes if needed.

## Status
Regression tests committed to main; execution and CI pending.
