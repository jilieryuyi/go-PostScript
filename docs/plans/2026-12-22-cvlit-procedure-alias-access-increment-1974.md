# Increment 1974 — Preserve procedure aliases and access through cvlit

## Scope
Ensure converting a procedure to a literal array creates a view over the original procedure storage and shares its restrictive access state.

## Findings
- The previous conversion used ArrayFrom, which copied Children into detached storage and initialized a fresh ReadWrite access state.
- Consequently, writes through the converted array did not update procedure storage, and readonly/executeonly/noaccess on the procedure could be bypassed through the converted array.
- ArrayViewForIdentity already provides the required storage alias and shared access-state contract.

## Changes
- Convert ProcedureKind to ArrayKind using ArrayViewForIdentity(Children, Identity).
- Propagate any view-construction error through cvlit/cvx conversion.
- Correct an existing executable-conversion test fixture to use a valid empty Children slice for its identity-bearing procedure.
- Add grouped regressions in vm/vm_test.go for writes-through, array-to-procedure restriction propagation, and procedure-to-array restriction propagation.

## Progress
- [x] Audit procedure-to-array conversion and shared composite access implementation.
- [x] Replace detached ArrayFrom conversion with ArrayViewForIdentity.
- [x] Propagate conversion errors without replacing the operand.
- [x] Add regression coverage in the existing VM test file.
- [ ] Run gofmt, focused/full Go tests, Race, configured Fuzz, Vet, coverage, and hosted CI.

## Validation
- Local Go toolchain execution is not available through the connected GitHub repository interface; no local test pass is claimed.
- Hosted Go CI is triggered by this commit; queued status is not a pass. Inspect concrete failures and repair them.
