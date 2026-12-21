# Increment 1967 — Procedure payload validation across cvx and length

## Scope
Continue the malformed procedure payload audit after Increment 1966. Validate procedure objects at additional public operator boundaries that previously treated a missing payload as an empty procedure.

## Findings and changes
- `cvx` previously marked any ProcedureKind executable without validating its child storage. An identity-bearing procedure with nil Children could therefore pass conversion and fail only later during execution.
- `length` previously returned zero for every ProcedureKind with nil Children, conflating a malformed identity-bearing procedure with a valid empty procedure.
- Both operators now reuse `requireProcedure`, matching the existing validation contract used by control operators, `bind`, and `cvlit`.
- Valid empty procedures represented by non-nil empty Children remain supported; legacy no-Identity empty procedures retain existing compatibility.
- Regression cases are consolidated in `vm/vm_test.go`; no new test file was created.

## Progress
- [x] Audit cvx and length procedure payload handling.
- [x] Validate cvx procedure payload before changing executable state.
- [x] Validate length procedure payload before returning a count.
- [x] Reuse shared validation for cvlit rather than maintaining a duplicate condition.
- [x] Add malformed-payload failure atomicity and valid-empty compatibility tests.
- [ ] Hosted Go CI completion for source commits `2905351` and `c57f6d4`.
- [ ] Local gofmt, focused/full tests, Race, Fuzz, Vet, and Lexer/Parser coverage gates.

## Validation notes
The two push-triggered Actions runs are queued at the time of this update. No local Go execution is claimed, and queued runs are not treated as passing.
