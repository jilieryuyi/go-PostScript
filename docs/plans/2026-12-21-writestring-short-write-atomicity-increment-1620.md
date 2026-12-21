# Increment 1620 — writestring short-write operand preservation

- [x] Exercise a writer that accepts only a prefix and returns no explicit error.
- [x] Verify writestring surfaces io.ErrShortWrite instead of reporting success.
- [x] Verify the partial external side effect is observable and both operands remain on the stack for caller recovery.
- [x] Keep coverage in the existing TestWriteStringAndWriteHexStringOperators in vm/vm_test.go; add no test file.
- [ ] Hosted CI acceptance: gofmt, full tests, race, fuzz, Vet, and Lexer/Parser 100% statement coverage.
