# Increment 1552 — interval integer extreme combinations

- Branch: `main`
- Status: **PLANNED**
- Scope: `getinterval` and `putinterval` integer-boundary validation.

## Work
- [ ] Cover MinInt64 and MaxInt64 as both interval start and count for arrays and strings.
- [ ] Verify failures preserve all operands and backing contents.
- [ ] Verify exact-end zero-length intervals remain valid for arrays and strings.
- [ ] Keep tests in existing `vm/vm_test.go`.
- [ ] Verify hosted CI on final main SHA.

## Conformance focus
Interval bounds must be checked without integer overflow. Valid zero-length intervals at the exact end are accepted; negative or unrepresentable ranges fail atomically.
