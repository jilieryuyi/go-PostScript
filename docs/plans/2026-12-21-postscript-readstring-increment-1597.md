# Increment 1597 — LanguageLevel 1 readstring operator

## Goal
Implement the byte-preserving PostScript readstring operator on top of caller-authorized runtime File objects.

## Work items
- [x] Register readstring in the standard VM operator registry.
- [x] Read bytes until the destination string is full or EOF is reached.
- [x] Return an actual-length substring and a boolean indicating whether the destination was filled.
- [x] Preserve unread destination suffix bytes and do not consume stream input for a zero-length destination.
- [x] Reject closed/unreadable files, malformed strings, and non-writable destination strings before changing operands.
- [x] Group full, partial-EOF, empty-destination, and access-error tests in existing vm/vm_test.go.
- [ ] Run gofmt, focused/full tests, Race, all Fuzz targets, Vet, and Lexer/Parser 100% coverage; repair all CI failures.

## Security and stream semantics
The operator reads only from a caller-supplied object.File. It does not resolve paths or create filesystem capabilities. A short read caused by EOF returns the bytes actually read and false; filling the destination returns true.

## Progress
Implementation and grouped tests committed directly to main. Hosted CI acceptance pending.
