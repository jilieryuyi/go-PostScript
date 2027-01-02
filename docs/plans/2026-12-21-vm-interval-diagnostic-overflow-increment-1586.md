# Increment 1586 — overflow-safe interval diagnostics

## Finding
`checkedInterval` correctly rejected intervals that exceed the composite length, using non-negative checks and subtraction-based bounds validation. However, its error message formatted the rejected end as `start + count` in int64. For large positive operands, that diagnostic addition could overflow and display a negative endpoint.

## Change
The diagnostic endpoint now uses `uint64(start) + uint64(count)`. Both operands are validated non-negative before this expression. The actual bounds validation and accepted interval behavior are unchanged.

## Regression coverage
Added `TestCheckedIntervalReportsOverflowSafeEndAndPreservesInputs` to the existing `vm/vm_test.go`. It checks MaxInt64 operands, the exact non-overflowing diagnostic endpoint, and input immutability.

## CI
Increment 1584 passed hosted CI #4121, including gofmt, full tests, race detector, all three fuzz jobs, Vet, and 100% Lexer/Parser statement coverage. Increment 1585 CI #4122 was queued at the time of this update.

## Validation
- [ ] Full tests and formatting.
- [ ] Race detector, fuzz jobs, Vet, and coverage.
- [ ] Hosted CI for the new commit.
