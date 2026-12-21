# Increment 1594 — LanguageLevel 1 file byte operators

## Goal
Use the new capability-limited object.File abstraction to implement the first byte-oriented file operators without adding ambient filesystem access.

## Work items
- [x] Register read, write, and closefile in the standard VM operator registry.
- [x] Implement read as file → integer true, or false at EOF.
- [x] Implement write as integer file → (no result), validating the byte range.
- [x] Implement closefile and consume the operand only after successful close.
- [x] Preserve operand stacks on invalid types, malformed file payloads, range errors, and access errors.
- [x] Keep VM regressions grouped in vm/vm_test.go; no new VM test file.
- [ ] Run gofmt, focused/full tests, Race, all Fuzz targets, Vet, and Lexer/Parser 100% coverage; repair any failures.

## Security boundary
Operators can use only an object.File supplied by the embedding caller. No path opening, current-directory access, or implicit host filesystem capability is introduced.

## Progress
Implementation and grouped tests committed directly to main. Hosted CI acceptance pending.
