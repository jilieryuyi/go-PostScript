# Increment 1804 — readstring/readhexstring shared stream position

## Goal
Verify that `readstring` and `readhexstring` consume the same file stream in sequence without losing, duplicating, or reordering bytes.

## Scope
- Extend the existing VM operator tests in `vm/vm_test.go`.
- Cover both operation orders: raw read followed by hexadecimal read, and hexadecimal read followed by raw read.
- Assert returned substrings, completion flags, and that successful reads do not implicitly close the file.
- Keep related tests together; do not create a new test file.
- No production change unless the regression demonstrates a concrete stream-position defect.

## Progress
- [x] Reviewed existing readhexstring boundary and token interoperability coverage.
- [x] Added both readstring/readhexstring operation orders to one consolidated VM test.
- [x] Asserted exact bytes and completion flags for each operation and open-file lifecycle.
- [x] Reused `vm/vm_test.go`; no new test file.
- [ ] Run gofmt and focused/full Go tests.
- [ ] Run Race, configured Fuzz targets, Vet, and lexer/parser 100% coverage gates.
- [ ] Monitor hosted CI; repair evidenced failures and continue development.

## Acceptance
- `readstring` then `readhexstring` returns AB then bytes 41 42.
- `readhexstring` then `readstring` returns bytes 41 42 then XYZ.
- Each full target reports true; no bytes are lost or consumed by the preceding operator beyond its requested output.
- File remains open after successful reads.
- CI state is recorded accurately.

Status: regression test committed; validation pending.
