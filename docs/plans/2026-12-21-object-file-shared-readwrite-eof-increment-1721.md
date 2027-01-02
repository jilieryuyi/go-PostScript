# Increment 1721 — shared ReadWrite endpoint after EOF

## Finding
A File may wrap the same object as both its reader and writer (for example, bytes.Buffer). Once a read observes EOF, the stable-EOF guard correctly prevents further host reads. However, appending through the same endpoint did not invalidate that EOF state, so newly written bytes remained permanently unreadable.

## Changes
- Detect when reader and writer are the same comparable endpoint at construction.
- After a successful non-empty write to that shared endpoint, clear the observed EOF and any deferred EOF marker.
- Preserve deferred non-EOF errors and behavior for distinct reader/writer endpoints.
- Add a regression in the existing ReadWrite file test group.

## Acceptance
- [x] Track identical reader/writer endpoints safely without comparing uncomparable dynamic values.
- [x] Clear EOF only after a successful positive-byte write to that same endpoint.
- [x] Preserve non-EOF deferred errors.
- [x] Reuse object/object_test.go; no new test source file.
- [ ] gofmt and focused/full tests, race, configured fuzz, Vet, and Lexer/Parser acceptance.
- [ ] Hosted CI reconciliation.

## Status
Implementation committed to main; validation and CI pending.
