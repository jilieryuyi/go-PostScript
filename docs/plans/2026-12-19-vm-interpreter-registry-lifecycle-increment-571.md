# Increment 571 — interpreter and registry lifecycle

- Date: 2026-12-19
- Branch: `main`
- [x] Audit Interpreter registry ownership: Interpreter retains the supplied OperatorRegistry pointer rather than a copied registry.
- [x] Confirm executable-name resolution checks dictionaries first, then performs a live Registry.Has/Execute lookup.
- [x] Test that an operator registered after dictionary initialization remains absent from the systemdict snapshot but is executable through the live registry fallback.
- [x] Test that an operator registered concurrently while a program is paused in a callback is visible to a subsequent executable name in that same program.
- [x] Test duplicate, empty-name, and nil-implementation registrations are rejected without replacing an existing operator.
- [x] Keep tests grouped in `vm/vm_test.go`.
- [ ] Run gofmt, go test ./vm, go test ./..., and go test -race ./vm; not executed through the current GitHub connection.
- [x] Record CI outcome: Go CI `50429143570` and Runner Diagnostic `50429143508` failed; both job records expose `steps=null` and `logs_url=null`, so no test output or actionable root cause is available.
