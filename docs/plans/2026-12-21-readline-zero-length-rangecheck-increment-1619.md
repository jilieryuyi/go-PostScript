# Increment 1619 — readline zero-length destination rangecheck

- [x] Verify readline rejects a zero-length destination with rangecheck.
- [x] Verify the rejected operation leaves the target string and operand stack unchanged.
- [x] Verify no input byte is consumed by the zero-length check; a later read still sees the first byte.
- [x] Keep the regression in the existing vm/vm_test.go readline test; add no test file.
- [ ] Hosted CI acceptance: gofmt, full tests, race, fuzz, Vet, and Lexer/Parser 100% statement coverage.
