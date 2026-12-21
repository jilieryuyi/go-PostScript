# Increment 1964 — Bind procedure payload validation

## Finding
The bind operator performed a direct ProcedureKind check instead of using the shared requireProcedure validator. Identity-bearing malformed procedure values with nil Children could therefore enter binding and be transformed as empty procedures.

## Changes
- Route bind through requireProcedure before traversing or mutating the procedure.
- Add a regression in the existing vm/vm_test.go for explicit error and operand preservation.

## Progress
- [x] Audit bind's procedure entry validation.
- [x] Reuse shared procedure payload validation.
- [x] Verify malformed operand remains unchanged on failure.
- [x] Keep regression in existing test file.
- [ ] gofmt and Go tests.
- [ ] Race, configured Fuzz, Vet, coverage, hosted CI.

Implementation committed to main; validation pending.
