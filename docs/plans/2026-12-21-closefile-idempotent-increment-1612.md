# Increment 1612 — closefile is idempotent for closed files

- [x] Make File.Close return nil when the wrapper is already closed, matching PostScript closefile semantics.
- [x] Ensure repeated close calls never repeat the underlying Close or output Flush.
- [x] Update lifecycle regression coverage for a second Close after both successful and failed first close operations.
- [x] Keep tests grouped in object/object_test.go; add no test file.
- [ ] Hosted CI acceptance: gofmt, full tests, race, fuzz, Vet, and Lexer/Parser 100% statement coverage.
- Reference: Adobe PostScript Language Reference, 3rd ed., closefile: closing an already closed file has no effect and causes no error.
