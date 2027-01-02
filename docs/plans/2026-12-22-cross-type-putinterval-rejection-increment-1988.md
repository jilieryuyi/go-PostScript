# Increment 1988 — Cross-type composite putinterval rejection

## Audit
The VM dispatches `putinterval` by destination kind. Array/Procedure destinations parse an array-like source, while String destinations parse a String source. The operator does not coerce between these composite types.

## Regression coverage
- Array destination with String source must fail.
- String destination with Array source must fail.
- Both failures preserve the complete operand stack and destination contents.
- Tests remain grouped in `vm/vm_test.go`; no new test file or production change.

## Progress
- [x] Audit composite type dispatch.
- [x] Add both cross-type regression cases.
- [x] Assert failure atomicity for operands and destination data.
- [x] Update plan, status, and log.
- [ ] gofmt, focused/full tests, Race, configured Fuzz, Vet, and coverage.
- [ ] Hosted CI terminal result for source SHA `f239f483b6eef96e49ebbf8cda292fd6e6c32a36`.

## Validation
No local Go validation was executed in this workflow. CI must validate the exact source commit; no passing result is claimed.
