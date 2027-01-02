# Increment 1613 — input files close automatically at EOF

- [x] Close readable files when a PostScript file-reading operation observes EOF.
- [x] Preserve deferred data+EOF behavior: return the final byte first and close on the following EOF observation.
- [x] Treat reads from an already-closed readable file as EOF.
- [x] Propagate underlying Close failures encountered during EOF handling.
- [x] Cover the shared readStreamByte path and the read operator in vm/vm_test.go.
- [ ] Hosted CI acceptance: gofmt, full tests, race, fuzz, Vet, and Lexer/Parser 100% statement coverage.
- Reference: Adobe PostScript Language Reference, 3rd ed., file input/output: input files are automatically closed when EOF is encountered.
