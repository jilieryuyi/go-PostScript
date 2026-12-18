# Increment 347 — Dictionary Delete at negative numeric boundaries

## Goal
Extend Delete-specific coverage for Integer/Real key identity around negative IEEE-754 precision boundaries, int64 minimum, fractional values, and infinities. Ensure deleting one key cannot remove a distinct numeric key.

## Checklist
- [ ] Add focused table-driven tests to existing `object/object_test.go`; no new test file.
- [ ] Verify exact `math.MinInt64` and Real `-2^63` aliases delete the same entry.
- [ ] Verify adjacent negative integers around `-2^53` remain distinct from the rounded Real key.
- [ ] Verify negative fractional and positive/negative infinity Real keys do not alias ordinary Integer keys.
- [ ] Verify Delete in each direction preserves the other distinct entry and reinsertion remains independent.
- [ ] Keep Dictionary tests grouped in the existing object test file.
- [ ] Run gofmt, focused tests, and `go test ./...` if an execution environment is available; otherwise record validation as unverified.
- [ ] Archive plan and append completion/verification details to development status and log.

## Scope
Test-only increment; no production change expected. CI/runner infrastructure failures do not block progress.
