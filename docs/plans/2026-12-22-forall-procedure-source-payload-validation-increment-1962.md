# Increment 1962 — Forall procedure-source payload validation

## Scope
Validate procedure objects used as the iterable source of forall. This is distinct from the callback procedure stored in the control marker.

## Changes
- Reject an identity-bearing ProcedureKind source with nil Children before snapshotting.
- Preserve compatibility for legacy manually constructed empty procedures without Identity.
- Add regression coverage for operand preservation and execution cleanup in vm/vm_test.go.

## Acceptance / progress
- [x] Audit snapshotForallValues procedure-source branch.
- [x] Reject malformed source payload before forall consumes either operand.
- [x] Verify source and callback operands remain intact and interpreter state is cleaned.
- [x] Keep test in existing vm/vm_test.go.
- [ ] gofmt and focused/full Go tests.
- [ ] Race, configured Fuzz, Vet, coverage, hosted CI.

## Status
Implementation committed to main; validation pending.
