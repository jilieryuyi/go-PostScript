# Increment 539 — numeric comparison boundary coverage

## Goal
Harden exact mixed Integer/Real comparison semantics at the int64 and IEEE-754 precision boundaries. Inspection found that the implementation already avoids float64-rounding integer operands: relational comparisons use exact rational representations and `eq` uses exact float-to-integer conversion. This increment adds focused regression coverage rather than changing correct comparison logic.

## Checklist
- [ ] Cover 2^53 adjacent integers and the next representable float for `eq` and `ne`.
- [ ] Cover MinInt64 and MaxInt64 against representable real boundary values.
- [ ] Cover fractional real values, subnormal values, and signed zero.
- [ ] Exercise all four relational operators around precision and int64 boundaries.
- [ ] Verify NaN and both infinities are rejected by relational operators without consuming operands.
- [ ] Keep tests grouped in `vm/vm_test.go`; run tests only where execution is available.
- [ ] Record CI state and validation limits.

## Validation policy
Do not alter numeric comparison implementation unless a concrete defect is demonstrated. Do not mark unexecuted tests as passed.
