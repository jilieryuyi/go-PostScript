# Increment 1616 — readstring rejects zero-length destinations

- [x] Return a rangecheck error when readstring receives a zero-length string.
- [x] Validate the condition before reading from the file or mutating operands.
- [x] Verify the next input byte remains available after the rejected operation.
- [x] Keep readstring operator tests grouped in vm/vm_test.go; add no test file.
- [ ] Hosted CI acceptance: gofmt, full tests, race, fuzz, Vet, and Lexer/Parser 100% statement coverage.
- Reference: Adobe PostScript Language Reference, 3rd ed., readstring: a zero-length string causes rangecheck.
