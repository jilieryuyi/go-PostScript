# Increment 2756 — dictionary forall access-mode and operand preservation audit

## Context

Dictionary `forall` now has regression coverage for snapshot behavior when the procedure overwrites values and changes dictionary membership. The next focused audit is access control: execute-only and no-access dictionaries must not leak entries through iteration, and a rejected `forall` invocation must preserve its operands.

## Scope

- Inspect the existing dictionary `forall` implementation and neighboring access-control operators.
- Verify behavior for execute-only and no-access dictionaries against PostScript access semantics.
- Add focused regression cases to the existing `vm/vm_test.go` only if implementation behavior or coverage is deficient.
- Assert error classification and operand-stack preservation on rejected invocations.
- Fix production code only if the audit demonstrates a real defect.
- Do not create a new test file.

## Status

- [x] Increment 2755 full-suite validation recorded from user feedback; no test rerun.
- [x] Audited `snapshotForallValues`: dictionary `forall` explicitly rejects execute-only and no-access dictionaries before operand consumption.
- [x] Added `TestForallRejectsUnreadableDictionaryWithoutConsumingOperands` to the existing `vm/vm_test.go`, covering both access modes and confirming operands/execution stack remain unchanged.
- [x] No production defect found; no production changes needed.
- [x] Full-suite validation confirmed by user feedback: `go test ./... -count=1 -v -timeout 300s` passed; no test rerun.
- Completion: audit, regression coverage, and full-suite validation complete (100%).

## Constraints

Develop directly on `main`. Keep related VM tests together in `vm/vm_test.go`. Avoid unnecessary test files. Ignore all CI results.
