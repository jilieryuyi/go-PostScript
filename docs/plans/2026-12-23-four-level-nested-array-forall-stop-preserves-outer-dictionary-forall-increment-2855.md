# Increment 2855 — Four-level nested Array Forall Stop preserves outer Dictionary Forall

## Goal
Verify that Stop from the first item of the innermost Array Forall unwinds four nested Array Forall scopes without preventing the enclosing Dictionary Forall from processing its next entry.

## Scope
- Reuse `vm/vm_test.go`; no new test file.
- Test-only unless a concrete production defect is demonstrated.
- Work directly on `main`; ignore CI.

## Coverage
- Outer Dictionary Forall iterates over two key/value entries.
- Each entry callback invokes four nested Array Forall levels.
- The innermost first element triggers Stop.
- Explicit `exec` invokes each nested procedure object.
- Assert exact key/value and nested operand sequence for both entries, stopped result and continuation marker per entry, execution stack cleanup, zeroed backing slots, and nil context execution stack.

## Progress
- [x] User confirms Increment 2854 full-suite test passes; mark VERIFIED / 100%.
- [x] Added the four-level nested Array Forall / outer Dictionary Forall regression to existing `vm/vm_test.go`.
- [x] No production code changed and no new test file created.
- [x] User confirms full `go test ./... -count=1 -v -timeout 300s` passes; runtime verification accepted.
- Status: VERIFIED / 100%. No test rerun performed.
