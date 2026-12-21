# Increment 1622 — writehexstring short-write behavior

- [x] Exercise writehexstring with a prefix-only writer and multi-byte encoded output.
- [x] Verify io.ErrShortWrite is returned when the encoded output is incomplete.
- [x] Verify file and string operands remain unchanged after the failure.
- [x] Reuse the existing write-string/write-hex-string test group in vm/vm_test.go; no new test file.
- [ ] Hosted CI acceptance: gofmt, full tests, race, fuzz, Vet, and Lexer/Parser 100% statement coverage.
