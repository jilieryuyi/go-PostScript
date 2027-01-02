# Increment 2854 — Four-level nested Array Forall Stop preserves outer String Forall

## Goal
Extend the Stop-unwinding regression matrix: when the first item of the innermost Array Forall executes Stop across four nested Array Forall scopes, each enclosing String Forall iteration must still complete its stopped result and the next character must run.

## Scope
- Keep the regression in the existing `vm/vm_test.go`; do not create a test file.
- Test-only unless execution reveals a concrete production defect.
- Work directly on `main`; ignore CI results.

## Coverage
- Outer String Forall iterates over `XY`.
- Each callback runs four nested Array Forall levels.
- The innermost first item triggers Stop.
- Use explicit `exec` at nested procedure boundaries.
- Assert exact operand order for both characters, both stopped booleans, execution-stack cleanup, zeroed backing slots, and detached context execution stack.

## Progress
- [x] Confirmed Increment 2853's corrected triple-nested regression is in place; user reports full `go test ./... -count=1 -v -timeout 300s` passes.
- [x] Added the four-level nested Array Forall / outer String Forall regression to existing `vm/vm_test.go`.
- [x] No production code changed and no new test file created.
- [x] User confirms full `go test ./... -count=1 -v -timeout 300s` passes; runtime verification accepted.
- Status: VERIFIED / 100%. No test rerun performed.
