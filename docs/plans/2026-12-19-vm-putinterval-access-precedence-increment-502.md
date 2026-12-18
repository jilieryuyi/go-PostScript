# Increment 502 — putinterval access precedence and atomic validation

## Goal
Make managed Array and String destination permission checks consistent and deterministic before source extraction and interval validation.

## Checklist
- [x] Inspect existing runtime accessors and mutation order.
- [x] Check managed Array destination write permission before destination snapshot/range validation.
- [x] Check String destination write permission before source extraction/range validation.
- [x] Add Array/String tests for access-vs-range error precedence.
- [x] Add Array/String tests for access-vs-unreadable-source precedence.
- [x] Verify operand stack remains unchanged on these failures.
- [ ] Run gofmt and focused go test ./vm.
- [ ] Run go test ./....
- [ ] Inspect CI and record outcome.

## Semantics
For managed composites, a non-writable destination reports its access error before source-read or interval errors. ReadOnly sources remain readable. Inline Array values have no managed access attribute and retain their existing value semantics.

## Validation
No local Go test result is claimed unless commands are actually executed. CI failures do not block later increments.
