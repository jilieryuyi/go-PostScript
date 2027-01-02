# Increment 1965 — Nested bind procedure payload validation

## Finding
The bind root operand now uses requireProcedure, but recursive binding still traversed nested ProcedureKind values without checking identity-bearing payload storage. A malformed nested procedure could be silently rewritten as an empty procedure.

## Changes
- Reject nested identity-bearing procedures with nil Children before recursion.
- Preserve legacy no-identity empty procedure compatibility.
- Add a regression to the existing vm/vm_test.go that checks failure and root operand preservation.

## Progress
- [x] Audit recursive bind traversal.
- [x] Validate nested procedure payload before descent.
- [x] Add regression in existing VM test file.
- [ ] gofmt and Go tests.
- [ ] Race, configured Fuzz, Vet, coverage, hosted CI.

Implementation committed to main; validation pending.
