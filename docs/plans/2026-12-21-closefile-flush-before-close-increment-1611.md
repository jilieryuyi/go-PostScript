# Increment 1611 — closefile flushes output before closing

- [x] Flush buffered output before closing write-only and read-write files, matching PostScript closefile semantics.
- [x] Attempt the underlying close even when output Flush fails, so the resource is not left open.
- [x] Preserve both Flush and Close errors when both operations fail.
- [x] Verify flush-before-close ordering, actual bufio.Writer payload delivery, read-only behavior, and terminal closed state.
- [x] Keep lifecycle tests grouped in object/object_test.go; add no test file.
- [ ] Hosted CI acceptance: gofmt, full tests, race, fuzz, Vet, and Lexer/Parser 100% statement coverage.
- Reference: Adobe PostScript Language Reference, 3rd ed., closefile: output files first perform flushfile.
