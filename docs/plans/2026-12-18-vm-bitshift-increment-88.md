# Increment 88 — VM bitshift operator

Date: 2026-12-18
Branch: main

## Scope
Implement the PostScript `bitshift` integer operator, using the VM's signed 64-bit integer representation.

## Changes
- Register `bitshift` in the standard operator registry.
- Positive counts shift left; negative counts shift right with sign extension.
- Handle counts at or beyond the word width, including MinInt64 without negation overflow.
- Reject non-integer and malformed payloads without consuming operands.
- Add focused cases to the existing `vm/vm_test.go`; do not create another test file.

## Acceptance
| Item | Status |
|---|---|
| Operator implementation | Complete (code written; runtime validation pending) |
| Boundary and invalid-input tests | Complete (written; execution pending) |
| Plan/status/log archive | Complete |
| gofmt / go test ./... | Pending |
| race / vet / fuzz / coverprofile | Pending |
| Lexer / Parser 100% statement coverage | Not accepted; requires real independent coverprofiles |

## Semantic note
The VM currently represents PostScript integers as signed int64. This increment therefore defines bitshift over a 64-bit two's-complement word. Revisit word-width compatibility if the object model later introduces a distinct PLRM integer-width profile.

## CI note
Runner startup failures with no executed steps are infrastructure diagnostics, not evidence that source tests passed or failed. Continue implementation independently.


## CI observation
- Go CI run `50275975296` and Runner Diagnostic run `50275974181` both concluded failure before runner startup (`runner_id=0`, `steps=[]`).
- This is an infrastructure failure; no Go test step ran. The increment remains implementation-complete but runtime validation-pending.
