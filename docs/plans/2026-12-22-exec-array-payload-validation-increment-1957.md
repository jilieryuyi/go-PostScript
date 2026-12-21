# Increment 1957 — Explicit exec array payload validation

## Scope
Reject malformed array objects passed to explicit `exec` without conflating a missing payload with a valid empty inline array.

## Changes
- Distinguish non-nil inline `Children` (including an empty slice) from pointer-backed runtime arrays.
- Reject ArrayKind objects with both `Value == nil` and `Children == nil`.
- Preserve the malformed operand and ensure no execution work is retained on failure.
- Keep related VM regressions in the existing `vm/vm_test.go`.

## Acceptance / progress
- [x] Audit parser conversion: inline arrays always allocate a non-nil Children slice, including empty arrays.
- [x] Update `scheduleExecObject` to reject missing array contents.
- [x] Add malformed-array failure-atomicity regression.
- [x] Add empty-inline-array success regression.
- [x] Consolidate tests in `vm/vm_test.go`.
- [ ] gofmt and focused/full Go tests.
- [ ] Race, configured Fuzz, Vet, and 100% Lexer/Parser coverage gates.
- [ ] Hosted Go CI acceptance; inspect and repair failures.

## Status
Implementation and regression tests committed to `main`; validation remains pending until CI executes. Local Go test execution is not claimed.
