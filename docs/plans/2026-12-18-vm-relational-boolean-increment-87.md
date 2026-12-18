# Increment 87 — VM relational and boolean operators

Date: 2026-12-18
Branch: main

## Scope
Implement PostScript numeric relational operators and boolean/bitwise operators.

## Changes
- Register and implement lt, le, gt, ge.
- Compare mixed Integer/Real operands without lossy int64-to-float64 conversion.
- Register and implement and, or, xor, not for Boolean logic and Integer bitwise operations.
- Add focused tests to vm/vm_test.go only; no test file proliferation.

## Acceptance
| Item | Status |
|---|---|
| Operator implementations | Complete (code written; runtime validation pending) |
| Focused regression tests | Written; execution pending |
| Plan/status/log archive | Complete |
| gofmt / go test ./... | Pending |
| race / vet / fuzz / coverprofile | Pending |
| Lexer / Parser 100% statement coverage | Not accepted; requires real coverprofile |

## Notes
String relational comparison is intentionally deferred pending a separate PLRM semantic review. CI runner allocation failures are tracked independently and do not block continued implementation.
