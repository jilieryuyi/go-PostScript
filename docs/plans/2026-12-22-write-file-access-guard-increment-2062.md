# Increment 2062 — write file access guard

## Scope
Make the single-byte PostScript `write` operator enforce file writability before validating the character operand, matching the explicit access checks already used by `writestring` and `writehexstring`.

## Work and acceptance
- [x] Audit `operatorWrite` and compare its access validation with the string-writing operators.
- [x] Reject files for which `CanWrite()` is false before byte-range validation or I/O.
- [x] Add a table-driven access matrix for read-only, write-only, and read-write files.
- [x] Verify a read-only file reports the access error even when the byte operand is out of range, preserving operands and producing no output.
- [x] Verify write-only and read-write files emit the expected byte and consume operands on success.
- [x] Reuse the existing grouped file-operator tests in `vm/vm_test.go`; no new test file.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, coverage, and inspect/repair hosted CI.

## Implementation
Production: c340cdc311212ce01917ec18676f580d33f7fdfd. Test and restoration of the existing grouped file tests: 927d3006f251fcf140068ad0cdedacf91a231d1d.

## Status
Implementation and regression coverage committed on main. Runtime validation and hosted CI acceptance pending; no test pass is claimed.
