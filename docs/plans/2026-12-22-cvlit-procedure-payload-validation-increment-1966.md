# Increment 1966 — cvlit procedure payload validation

## Finding
cvlit converted ProcedureKind directly to a literal ArrayKind using ArrayFrom(Children). For an identity-bearing procedure with nil Children, this silently manufactured an empty array and hid malformed source storage.

## Changes
- Reject malformed identity-bearing procedure payloads before cvlit conversion.
- Preserve legacy no-identity empty procedures.
- Add a regression to the existing vm/vm_test.go for error and operand preservation.

## Progress
- [x] Audit procedure-to-array conversion in cvlit.
- [x] Reject missing payload before conversion.
- [x] Add regression in existing test file.
- [ ] gofmt and Go tests.
- [ ] Race, configured Fuzz, Vet, coverage, hosted CI.

Implementation committed to main; validation pending.
