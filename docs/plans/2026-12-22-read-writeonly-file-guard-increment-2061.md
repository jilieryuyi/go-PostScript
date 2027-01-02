# Increment 2061 — read rejects write-only files

## Scope
Align the single-byte PostScript `read` operator with file access permissions while preserving the established repeated-EOF behavior.

## Work and acceptance
- [x] Audit `operatorRead` and `object.File` access semantics.
- [x] Reject `FileWriteOnly` explicitly before attempting a read.
- [x] Preserve repeated reads on a readable file closed after EOF: they continue to return false rather than an access error.
- [x] Add a regression test proving write-only rejection preserves the operand stack and causes no output side effect.
- [x] Reuse the existing VM test file; no new test file.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, coverage, and inspect/repair hosted CI.

## Implementation
Production fix: 2c111431cc1fe7cdd5dbc1214a85a1af06c808ca. Regression test: 4e5d080076496db102e748162ddc14c8924b8897.

## Status
Implementation and regression test committed on main. Runtime validation and hosted CI acceptance pending; no test pass is claimed.
