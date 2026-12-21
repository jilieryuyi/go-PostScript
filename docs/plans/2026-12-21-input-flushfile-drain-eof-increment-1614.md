# Increment 1614 — input flushfile drains through EOF

- [x] Drain all remaining input bytes through EOF, not only bytes currently buffered by the host reader.
- [x] Keep ordinary input files open after flushfile, as required by PostScript semantics.
- [x] Retain an explicit deferred EOF after draining so one-shot readers still report EOF on the next read.
- [x] Preserve wrapper pushback and deferred non-EOF errors when draining fails.
- [x] Keep deferred EOF observable after Flush while discarding wrapper pushback.
- [x] Retain buffered-reader Discard error and short-discard handling before draining the remainder.
- [x] Group object-layer regressions in object/object_test.go and VM operator regressions in vm/vm_test.go; add no test files.
- [ ] Hosted CI acceptance: gofmt, full tests, race, fuzz, Vet, and Lexer/Parser 100% statement coverage.
- Reference: Adobe PostScript Language Reference, 3rd ed., flushfile: input files are read and discarded through EOF; flushfile does not close an ordinary file.
