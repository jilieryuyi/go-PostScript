# Increment 1621 — write single-byte short-write behavior

- [x] Exercise the PostScript write operator with a writer returning (0, nil).
- [x] Verify the operator returns io.ErrShortWrite.
- [x] Verify the integer and file operands remain unchanged on failure.
- [x] Verify no output byte was accepted.
- [x] Keep the regression in vm/vm_test.go alongside existing file operator tests; add no test file.
- [ ] Hosted CI acceptance: gofmt, full tests, race, fuzz, Vet, and Lexer/Parser 100% statement coverage.
