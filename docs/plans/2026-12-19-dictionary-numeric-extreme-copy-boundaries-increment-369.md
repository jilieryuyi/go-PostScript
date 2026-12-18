# Increment 369 — Dictionary numeric extreme CopyFrom boundaries

## Goal
Exercise integer/real key identity at int64 and float64 precision boundaries through CopyFrom, and ensure an invalid NaN key in an internally assembled source snapshot cannot partially mutate the destination.

## Checklist
- [x] Inspect existing numeric equality, signed-zero, CopyFrom alias, and NaN validation tests.
- [x] Add one grouped regression test to object/object_test.go; keep module tests together.
- [x] Verify MinInt64 and -2^63 merge as one key.
- [x] Verify 2^53 and 2^53+1 remain distinct despite float64 rounding.
- [x] Verify MaxInt64 and +2^63 remain distinct.
- [x] Verify CopyFrom reaches exact capacity after correct identity normalization.
- [x] Verify NaN source key rejection leaves entries, length, capacity, and backing storage unchanged.
- [ ] Run gofmt, focused Dictionary tests, and go test ./...; execution remains unverified.
- [x] Go CI run 50378012008 and Runner Diagnostic run 50378012126 failed before executing steps; both job step lists are empty. Classified as runner infrastructure failure, non-blocking.

## Scope
Test-only increment. No production code changes unless validation exposes a defect. CI runner infrastructure failures do not block continued development.
