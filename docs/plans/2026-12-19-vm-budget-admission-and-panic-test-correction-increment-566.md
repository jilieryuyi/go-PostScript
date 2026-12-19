# Increment 566 — budget admission and panic-test correction

- Date: 2026-12-19
- Branch: `main`
- [x] Audit execution-budget accounting at operator boundaries: registry dispatch consumes one tick, callback-internal Tick calls consume additional budget, and the next program object must fail admission once the budget is exhausted.
- [x] Add grouped regression coverage proving an operator cannot continue into a later program object after consuming the remaining budget, even if it ignores the expected failed extra Tick.
- [x] Correct Increment 565's panic regression expectation: OperatorRegistry deliberately recovers callback panics and returns an operator error; Execute therefore performs its normal error rollback rather than re-panicking through the VM boundary.
- [x] Verify the panic-originated operator error still rolls back temporary dictionary scopes and leaves the interpreter reusable.
- [x] Keep all tests in the existing `vm/vm_test.go`; no test file proliferation.
- [ ] Run `gofmt`, `go test ./vm`, and `go test ./...`; unavailable through the current GitHub connection, no pass claimed.
- [x] Record CI outcome: Go CI `50428372234` and Runner Diagnostic `50428372244` failed; job records expose `steps=null` and `logs_url=null`, so test output and root cause are unavailable.
