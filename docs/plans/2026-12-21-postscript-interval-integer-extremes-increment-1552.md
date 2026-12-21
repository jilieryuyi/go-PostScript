# Increment 1552 — interval integer extreme combinations

- Branch: `main`
- Status: **IMPLEMENTED — HOSTED CI PENDING**
- Scope: `getinterval` and `putinterval` integer-boundary validation.

## Work
- [x] Covered MinInt64 and MaxInt64 as interval starts and counts for array and string getinterval; covered extreme starts for putinterval.
- [x] Verified failures preserve operands and backing contents.
- [x] Verified exact-end zero-length getinterval for arrays and strings.
- [x] Kept tests in existing `vm/vm_test.go`.
- [ ] Verify hosted CI on final main SHA.

## Conformance focus
Interval bounds must be checked without integer overflow. Valid zero-length intervals at the exact end are accepted; negative or unrepresentable ranges fail atomically.
