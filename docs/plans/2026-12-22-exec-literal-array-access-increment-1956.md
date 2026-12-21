# Increment 1956 — Explicit exec on literal arrays and access boundaries

## Scope
Close a focused regression gap between ordinary executable-array dispatch and the explicit PostScript `exec` operator.

## Changes
- Add a regression proving explicit `exec` invokes a literal (non-executable) reference-backed array.
- Verify an `ExecuteOnly` array can be executed without granting read access.
- Verify a `NoAccess` array is rejected, the operand remains intact, and pending execution state is cleaned up.
- Keep both related cases in the existing `vm/vm_test.go`; do not add a test file.

## Acceptance / progress
- [x] Trace `operatorExec` → `scheduleExecObject` → `Array.ExecutableValues` access behavior.
- [x] Add execute-only literal-array integration regression.
- [x] Add no-access rejection and failure-atomicity regression.
- [x] Consolidate tests in `vm/vm_test.go`.
- [ ] gofmt and focused/full Go tests.
- [ ] Race, configured Fuzz, Vet, and 100% Lexer/Parser coverage gates.
- [ ] Hosted Go CI for the source commit; inspect and repair any failures.

## Status
Implementation and regression tests committed to `main`; validation remains pending until CI executes. No local Go test execution is claimed.
