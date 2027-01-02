# Increment 1600 — LanguageLevel 1 bytesavailable operator

## Goal
Expose the PostScript bytesavailable query for caller-authorized readable File objects without blocking or guessing the underlying stream's remaining length.

## Work items
- [x] Track whether EOF has been observed by the runtime File wrapper.
- [x] Report remaining bytes for readers that expose a non-blocking Len() count.
- [x] Report buffered bytes for readers that expose Buffered().
- [x] Include one pending pushback byte in a known availability count.
- [x] Return -1 when EOF has been observed or the reader cannot report an immediate count.
- [x] Reject closed, malformed, and non-readable file operands without changing the operand stack.
- [x] Register LanguageLevel 1 bytesavailable and group tests in object/object_test.go and vm/vm_test.go.
- [ ] Hosted CI: gofmt, full tests, Race, all Fuzz targets, Vet, Lexer/Parser 100% statement coverage; repair failures.

## Semantics and security
The query never probes an unknown reader by reading it, because that would consume input or block. It only uses explicit non-blocking count interfaces. File path resolution and filesystem permissions remain outside object.File.

## Progress
Implementation and grouped tests committed directly to main. Hosted CI acceptance pending.
