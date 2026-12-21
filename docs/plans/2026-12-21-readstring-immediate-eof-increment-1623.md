# Increment 1623 — readstring immediate EOF behavior

- [x] Cover a readable file that reaches EOF before supplying any bytes.
- [x] Assert readstring returns an empty substring and false completion.
- [x] Assert the destination string remains byte-for-byte unchanged.
- [x] Reuse the existing readstring operator test group in vm/vm_test.go; no new test file.
- [ ] Hosted CI acceptance: gofmt, full tests, race, fuzz, Vet, and Lexer/Parser 100% statement coverage.
