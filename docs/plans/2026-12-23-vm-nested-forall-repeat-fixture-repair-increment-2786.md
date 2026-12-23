# Increment 2786 — nested forall/repeat error-recovery fixture repair

## Goal
Correct control-operator test fixtures so the nested executable-array error occurs inside the intended forall/repeat procedure scope.

## Findings and changes
- `forallBody` was represented as an executable `ArrayKind`. Ordinary executable arrays expand immediately during program execution, so the body ran before the `forall` operator consumed its operands. Changed it to `ProcedureKind` with `Children`, matching the procedure operand contract.
- `repeatBody` on current `main` was already represented as `ProcedureKind` with `Children`, matching `operatorRepeat`. Added an explanatory comment. The reported leftover count of 3 does not match this current fixture construction; validate against this commit before considering a production-code change.
- Kept the nested executable array inside each procedure as the intended runtime-error trigger.

## Constraints
- Direct commit to `main`.
- Existing `vm/vm_test.go` only; no new test files.
- No production changes and no weakened assertions without reproducible evidence.
- Ignore CI; await user full-suite feedback.

## Checklist
- [x] Correct forall procedure fixture.
- [x] Recheck and document repeat procedure fixture contract.
- [x] Static review of modified test source.
- [ ] Await `go test ./... -count=1 -v -timeout 300s` feedback.

## Status
Fixture repair complete; runtime validation pending (about 90%).

- Test commit: `c523f3155ae2d4b60070f90dea09caeeeb12710d`.