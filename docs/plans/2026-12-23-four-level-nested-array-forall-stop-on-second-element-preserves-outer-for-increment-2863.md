# Increment 2863 — Second-element Stop preserves four-level outer For continuation

## Goal
Verify that Stop on the second element of the innermost Array Forall unwinds all four nested Array Forall scopes while the enclosing PostScript `for` loop resumes its next iteration.

## Scope
- Work directly on `main`; ignore CI.
- Reuse `vm/vm_test.go`; do not create a new test file.
- Test-only unless a concrete production defect is demonstrated.
- Build on the established Increment 2857 first-element outer-For regression and Increment 2862 second-element Repeat regression.

## Coverage
- Run two outer `for` iterations, each entering four nested Array Forall levels.
- The innermost Array Forall consumes/discards 11, triggers Stop on 22, and does not process 33 in the interrupted iteration.
- Confirm the outer `for` loop resumes at its next index after `stopped` catches the Stop condition.
- Assert exact operand order including both loop indices, nested values, stopped results, and continuation markers.
- Assert execution-stack cleanup, zeroed backing slots, and nil context execution stack.

## Progress
- [x] Increment 2862 accepted from user-provided full-suite result; no redundant test rerun.
- [x] Reviewed existing first-element outer-For coverage and second-element outer-Repeat coverage to isolate the missing combination.
- [ ] Add focused regression to existing `vm/vm_test.go`.
- [ ] Review exact operand sequence and cleanup assertions.
- [ ] Await user-provided full-suite result; do not rerun preemptively.
- Status: planned; implementation pending (20%).
