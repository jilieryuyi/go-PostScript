# Increment 2808 — Repeat + Forall nested executable-array budget exhaustion

## Goal
Cover budget exhaustion while an executable array is evaluated beneath both Repeat and Forall continuation scopes.

## Checklist
- [x] Audit existing nested executable-array budget-exhaustion tests and identify Repeat+Forall as an uncovered pair.
- [x] Add the regression to the existing `vm/vm_test.go`; do not create another test file.
- [x] Assert exact step count and exhausted remaining budget.
- [x] Assert partial nested-array values and ordering.
- [x] Assert execution stack and backing-slot cleanup.
- [x] Assert caller execution stack and sentinel restoration.
- [x] Assert execution guard release and interpreter reuse after budget extension.
- [ ] Await user-reported full `go test ./... -count=1 -v -timeout 300s` result.

## Implementation
- Test: `TestExecuteNestedExecutableArrayBudgetExhaustionUnwindsRepeatForallScopesAndAllowsReuse`
- File: `vm/vm_test.go`
- Test commit: `354720e38968e57d1215a22e63a863b0405acafb`
- No production code changes; no new test files.

## Status
Implemented and statically reviewed. Runtime validation pending user feedback (approximately 90%).
