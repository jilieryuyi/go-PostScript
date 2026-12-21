# Increment 1633 — EOF close-error propagation for read

## Goal
Verify that PostScript `read` reports an underlying resource-close failure when EOF triggers implicit input-file closure, without consuming or mutating its operand.

## Changes
- Add one grouped regression to the existing `vm/vm_test.go`.
- Use an empty input stream and a counting closer that returns a sentinel error.
- Assert error identity via `errors.Is`, terminal file state, exactly-once host close, and operand-stack preservation.

## Validation
- [ ] Targeted VM test.
- [ ] Full Go test suite.
- [ ] gofmt and go vet.
- [ ] Race and configured fuzz/coverage CI jobs.
- [ ] Hosted GitHub Actions acceptance.

## Constraints
- Work directly on `main`.
- Do not add a new test file for a single operator case.
- CI failures are to be diagnosed and fixed while development continues.
