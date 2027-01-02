# Increment 1961 — Control-marker procedure payload validation

## Scope
Harden the second procedure expansion path: control markers created by repeat/loop/for/stopped/forall validate their stored procedure before scheduling.

## Changes
- Reject marker procedures with stable composite identity but absent child storage.
- Preserve compatibility for manually constructed legacy empty procedures without an identity token.
- Extend the existing execution-marker table test and add a repeat integration regression.
- Keep all tests in vm/vm_test.go.

## Acceptance / progress
- [x] Audit validateExecutionMarker and pushProcedureScope.
- [x] Reject malformed identity-bearing procedure payloads before stack mutation.
- [x] Verify repeat leaves operands intact and interpreter execution state is cleaned.
- [x] No additional test file.
- [ ] gofmt and focused/full Go tests.
- [ ] Race, configured Fuzz, Vet, coverage, hosted CI.

## Status
Implementation committed to main; validation pending.
