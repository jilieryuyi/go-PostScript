# Increment 1805 — readline and string-reader interoperation

## Goal
Verify that `readline` leaves the stream positioned at the first byte after LF, CRLF, and bare-CR line endings, and that subsequent `readstring` / `readhexstring` calls receive those bytes exactly once.

## Scope
- Extend the existing `vm/vm_test.go` file.
- Cover LF followed by readstring, CRLF followed by readhexstring, and bare CR pushback followed by each string reader.
- Assert line contents, termination flag, subsequent payload, completion flag, and file remains open.
- No additional test file; no production change unless a reproducible regression is exposed.

## Progress
- [x] Audited `operatorReadLine` terminator handling and bare-CR one-byte pushback.
- [x] Added a table-driven regression for LF, CRLF, and bare CR with both following string-reader operators.
- [x] Reused existing VM test file; no production source change.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run Race, configured Fuzz, Vet, and lexer/parser coverage gates.
- [ ] Monitor hosted CI and remediate evidenced failures.

## Acceptance
- readline returns the line content without terminator and true for all covered line endings.
- The following reader returns exactly the remaining raw or decoded bytes.
- No duplicated, lost, or prematurely consumed bytes.
- File remains open after successful reads.
- Validation/CI status recorded without treating queued checks as passing.

Status: regression test committed; validation pending.
