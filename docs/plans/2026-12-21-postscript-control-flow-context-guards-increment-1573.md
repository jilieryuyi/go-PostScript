# Increment 1573 — control-flow operator context safety

## Scope
Harden direct calls to the PostScript control-flow operators against nil or incomplete execution contexts. This is a host-side API safety requirement; valid interpreter execution semantics must remain unchanged.

## Implementation
- [x] Add nil-context validation to the shared active execution-stack accessor so `exit` and all scheduling operators fail safely.
- [x] Validate the operand stack before access in `if`, `ifelse`, `repeat`, `loop`, `stop`, and `stopped`.
- [x] Add consolidated nil-context and missing-operand-stack regressions to existing `vm/vm_test.go`.
- [x] Keep all control-flow tests together; do not add a separate test file.
- [ ] Run gofmt, focused VM tests, full `go test ./...`, race, fuzz targets, vet, and hosted CI on the exact final main SHA.

## Acceptance
No control-flow operator panics when directly called with a nil context; operators that inspect operands reject a missing operand stack with an error. Existing control-flow semantics and failure atomicity tests remain passing.
