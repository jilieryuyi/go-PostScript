# Increment 89 — VM unary numeric operators

Date: 2026-12-18
Branch: main
Base: 293aceb7a168229a570f80d8dcddc5e56a430fa1

## Goal
Expand the core PostScript numeric operator set with the unary arithmetic and real-number functions needed by ordinary programs. Keep parser/lexer coverage as an independent priority and do not create extra test files.

## Work items

| ID | Work | Acceptance | Status |
|---|---|---|---|
| P89-01 | Register `neg`, `abs`, `ceiling`, `floor`, `round`, `truncate`, `sqrt`, `ln`, `log`, `sin`, `cos` | Names resolve through standard registry and systemdict | Planned |
| P89-02 | Implement integer-preserving unary arithmetic and real rounding | Correct signed boundaries; reject integer overflow without consuming operand | Planned |
| P89-03 | Implement real math functions | Finite inputs/results; domain errors are explicit; trig inputs use degrees | Planned |
| P89-04 | Add regression tests in existing `vm/vm_test.go` | Normal values, boundaries, domain errors, malformed payloads and stack preservation | Planned |
| P89-05 | Update capability matrix, plan, status and development log | Code-written and test-executed states remain distinct | Planned |
| P89-06 | Run gofmt, `go test ./...`, race, vet and fuzz where execution is available | Record actual command output; no inferred pass | Pending |
| P89-07 | Check CI and Runner Diagnostic | Runner-start failures are recorded as infrastructure failures and do not block next increment | Pending |
| P89-08 | Generate independent lexer/parser coverprofiles | Both reach 100.0% statement coverage before acceptance | Pending |

## Semantics and safeguards
- Integer `neg` and `abs` preserve IntegerKind when representable; MinInt64 overflow returns an error and leaves the operand untouched.
- Integer inputs to `ceiling`, `floor`, `round`, and `truncate` remain unchanged. Real inputs return finite RealKind values.
- `round` uses PostScript-style nearest-integer rounding with ties away from zero.
- `sqrt`, `ln`, and `log` return RealKind; negative square-root inputs and non-positive logarithm inputs fail without consuming operands.
- `sin` and `cos` interpret angles in degrees. Non-finite inputs or results are rejected.
- This increment deliberately does not implement binary `exp` or `atan`; those require separate operand-order and angle-normalization tests.

## Test and CI policy
No Go test, race, vet, fuzz, or coverage result is considered passing until an actual execution result is available. A workflow that fails before any runner/job steps is infrastructure evidence only. Parser and lexer 100% coverage remains unaccepted until independently measured from real coverprofiles.
