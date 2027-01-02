# Increment 1615 — readhexstring ignores non-hexadecimal input

- [x] Ignore every non-hexadecimal byte while scanning input, not only PostScript whitespace.
- [x] Continue pairing hexadecimal nibbles across ignored bytes.
- [x] Preserve existing EOF padding and partial-result behavior.
- [x] Replace the incorrect invalid-digit error regression with a specification-based mixed-input test.
- [x] Keep operator tests grouped in vm/vm_test.go; add no test file.
- [ ] Hosted CI acceptance: gofmt, full tests, race, fuzz, Vet, and Lexer/Parser 100% statement coverage.
- Reference: Adobe PostScript Language Reference, 3rd ed., readhexstring: non-hexadecimal characters are ignored.
