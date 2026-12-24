# Increment 3623 — Atomic token-to-object conversion matrix

## Goal
Strengthen PostScript object-model conversion coverage across every supported atomic lexer token kind, including immediate-evaluation and encoded system names, and verify malformed payloads are rejected consistently.

## Scope
- Add one table-driven regression test to the existing object/object_test.go.
- Exercise null, integer, real, boolean, string, executable name, literal name, immediately evaluated name, encoded name, and mark conversions.
- Exercise malformed payload types for every payload-bearing atomic kind, plus illegal payloads on null/mark and a structural token supplied as an atom.
- Verify converted kind, payload identity/value, executable attribute, and nil result on invalid input.
- No production-code change and no new test file.

## Validation
- Await user-reported `go test ./... -json -timeout=300s`.
- Hosted CI is intentionally ignored.

## Progress
IMPLEMENTED / 90% — awaiting local full-suite validation.
