# Increment 1617 — readline rangechecks a full unterminated buffer

- [x] Return rangecheck when readline fills its destination before encountering CR, LF, or CRLF.
- [x] Reject before mutating the destination string or operand stack.
- [x] Preserve the unread remainder so a later larger-buffer read can continue from the next input byte.
- [x] Keep line-reading tests grouped in vm/vm_test.go; add no test file.
- [ ] Hosted CI acceptance: gofmt, full tests, race, fuzz, Vet, and Lexer/Parser 100% statement coverage.
- Reference: Adobe PostScript Language Reference, 3rd ed., readline: filling the string before a line terminator causes rangecheck.
