# Increment 1618 — bytesavailable counts pushback for unknown readers

- [x] Verify an opaque reader with indeterminate availability reports -1 before pushback.
- [x] Verify one wrapper-level unread byte reports exactly 1 even when the underlying reader exposes no Len/Buffered method.
- [x] Verify consuming that pushed-back byte returns availability to -1 until EOF is observed.
- [x] Cover both object.File and the PostScript bytesavailable operator.
- [x] Keep object tests in object/object_test.go and VM tests in vm/vm_test.go; add no test files.
- [ ] Hosted CI acceptance: gofmt, full tests, race, fuzz, Vet, and Lexer/Parser 100% statement coverage.
