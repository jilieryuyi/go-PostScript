# Increment 1591 — executable and access-check operators

## Goal
Implement the PostScript LanguageLevel 1 `xcheck`, `rcheck`, and `wcheck` operators with consistent runtime-object and composite-access semantics.

## Work items
- [x] Register all three operators in the standard registry.
- [x] Implement executable checks for names, operators, procedures, arrays, strings, and scalar objects.
- [x] Implement read/write checks for arrays, strings, and dictionaries using their current access mode.
- [x] Return the correct scalar-object defaults: readable, not writable.
- [x] Preserve operands on malformed composite payload errors.
- [x] Verify scalar rcheck/wcheck defaults and ensure stray Executable flags never make scalar objects pass xcheck.
- [x] Group coverage in existing `vm/vm_test.go`; do not add a test file.
- [x] CI #4183 (run 50757044767, source commit ef7212e5) passed gofmt, full tests, Race, all three Fuzz targets, Vet, and 100% Lexer/Parser statement coverage.

## Acceptance
- [x] All planned semantic and failure-atomicity regressions pass.

## Semantics and constraints
- `xcheck` observes object executability; it does not execute the operand.
- `rcheck` is false for execute-only and no-access composites, true for readable composites and non-composite objects.
- `wcheck` is true only for read-write composites; scalar objects are not writable.
- Malformed runtime composite payloads are rejected without consuming the operand.
- This is a targeted operator checkpoint, not a claim that the full Type/Access domain is conformant.

## Progress
Implementation and grouped tests committed directly to `main`; hosted CI acceptance pending.
