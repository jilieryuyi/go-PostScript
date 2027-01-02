# Increment 1598 — LanguageLevel 1 string write operators

## Goal
Complete the raw and hexadecimal PostScript string-to-file write operators using caller-authorized File capabilities.

## Work items
- [x] Register writestring and writehexstring in the standard operator registry.
- [x] Implement writestring as a byte-preserving write of readable PostScript string contents.
- [x] Implement writehexstring as uppercase hexadecimal output for each source byte.
- [x] Validate writable/open files and readable source strings before any output.
- [x] Keep operands intact on validation and I/O errors; report short writes rather than silently consuming operands.
- [x] Group raw/hex output, access-error, and operand-preservation tests in existing vm/vm_test.go.
- [ ] Run gofmt, focused/full tests, Race, all Fuzz targets, Vet, and Lexer/Parser 100% coverage; repair all CI failures.

## Semantics and boundaries
Both operators write only to a caller-provided writable object.File. writestring emits raw bytes; writehexstring emits two uppercase hexadecimal digits per byte without separators. External partial I/O cannot be rolled back; on any reported write error, operands remain available to the caller.

## Progress
Implementation and grouped tests committed directly to main. Hosted CI acceptance pending.
