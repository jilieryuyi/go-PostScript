# Increment 1951 — parsed-source dictionary lifecycle integration

## Scope
Add end-to-end regression coverage through the complete source pipeline:
PostScript source text → lexer/parser → object conversion → interpreter execution.

## Changes
Added two table-driven integration scenarios to the existing `vm/vm_test.go`:
- Nested dictionary shadows an outer binding; `undef` removes the inner binding; `load` then resolves the outer value.
- Nested dictionary shadows an outer binding; `store` updates the nearest binding; after `end`, lookup resolves the unchanged outer value.

Each scenario verifies successful parsing and conversion, final operand values, restoration of dictionary-stack depth, and the final outer `userdict` binding. Tests are consolidated in the existing VM test file.

The `undef` source scenario explicitly supplies `currentdict` before the key, matching the PostScript operator stack contract.

## Validation
- Commits: `93397457037dbd0d6b725a4cd13fa648697d883d` (initial tests), `d1d399d7354eaf4518f1dd3de8ad6bc717fd6ff9` (corrected `undef` operands).
- Hosted workflow lookup immediately after commit did not yet return a run.
- No local Go test, gofmt, Race, Fuzz, or Vet execution is claimed.

## Status
Integration regression added; hosted CI acceptance pending.
