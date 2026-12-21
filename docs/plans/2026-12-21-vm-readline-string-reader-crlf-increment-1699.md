# Increment 1699 — Readline-to-string-reader CRLF continuity

## Goal
Exercise a line read followed immediately by a fixed-length string read on the same file, with a CRLF delimiter between the two operations.

## Scope
- Read `line` from `line\r\nAB` using readline.
- Confirm CRLF is consumed as one line terminator and the result flag is true.
- Read the following `AB` with readstring on the same file.
- Confirm the file remains open and its closer is not invoked.
- Keep the test beside existing file-read operator tests in vm/vm_test.go.

## Acceptance
- [x] Add readline → readstring CRLF stream-continuity regression.
- [x] Verify both result payloads and completion flags.
- [x] Verify shared file lifecycle remains open throughout.
- [ ] gofmt and focused tests pass.
- [ ] Full Go tests, race, configured fuzz, Vet, and Lexer/Parser acceptance pass.
- [ ] Hosted CI reconciled; fix any evidenced failures.

## Status
Regression committed; validation pending.