# Increment 2858 — Four-level nested Array Forall Stop preserves outer Loop

## Goal
Verify that Stop from the first item of the innermost Array Forall unwinds four nested Array Forall scopes while the enclosing unbounded Loop continues and exits through its own explicit condition.

## Scope
- Reuse `vm/vm_test.go`; no new test file.
- Test-only unless a concrete production defect is demonstrated.
- Work directly on `main`; ignore CI.

## Coverage
- Outer Loop starts at counter 0 and exits after reaching 2.
- Each iteration invokes four nested Array Forall levels.
- The innermost first element triggers Stop.
- Explicit `exec` invokes nested procedure objects.
- The interrupted element and stopped result are removed before incrementing the outer Loop counter.
- Assert final counter, execution stack cleanup, zeroed backing slots, and nil context execution stack.

## Progress
- [x] User confirms Increment 2857 full-suite test passes; mark VERIFIED / 100%.
- [x] Added the four-level nested Array Forall / outer Loop regression to existing `vm/vm_test.go`.
- [x] No production code changed and no new test file created.
- [ ] Re-run full suite after correcting cleanup of all four interrupted Forall elements plus the stopped result.
- Status: implementation corrected; runtime verification pending.
