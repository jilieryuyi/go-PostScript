# Increment 1607 — deferred errors and EOF across input flush

- [x] Verify input Flush reports a deferred non-EOF reader error instead of pretending the stream drained successfully.
- [x] Verify wrapper pushback and the deferred non-EOF error remain observable after a failed Flush.
- [x] Verify deferred EOF remains observable after Flush while wrapper pushback is discarded.
- [x] Reuse dataAndErrorReader and keep tests in object/object_test.go.
- [ ] Hosted CI acceptance: gofmt, full tests, race, fuzz, Vet, and Lexer/Parser 100% statement coverage.
- Semantics refined by Increment 1614: input flushfile drains the stream to EOF; non-EOF errors are returned and EOF itself does not close the ordinary file.
