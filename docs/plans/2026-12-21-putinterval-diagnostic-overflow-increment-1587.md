# Increment 1587 — putinterval diagnostic overflow and failure-state regression

## Finding
The array and string branches of `operatorPutInterval` validated bounds safely using subtraction, but formatted an out-of-range end with `start + int64(source length)`. A MaxInt64 start with a non-empty source could overflow and produce a negative diagnostic endpoint.

## Change
Both error formatting expressions now calculate the end in uint64. This does not alter interval acceptance or mutation behavior.

## Tests
- Extended `TestArrayPutIntervalInvalidIntegerBoundariesAreAtomic` to assert the MaxInt64 endpoint.
- Added `TestStringPutIntervalMaximumStartDiagnosticDoesNotOverflow` to assert the unsigned endpoint, unchanged operand stack, and unchanged destination bytes.
- Kept tests in `vm/vm_test.go`; no new test file.

## Validation
- [ ] gofmt and full Go tests.
- [ ] Race detector, fuzz, Vet, Lexer/Parser coverage.
- [ ] Hosted CI for this commit.
