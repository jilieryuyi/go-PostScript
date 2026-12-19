# Increment 782 — Dictionary parity and nested EOF recovery

- [x] Archive this plan before implementation on main.
- [ ] Add focused fuzz coverage to existing `parser/parser_test.go`; do not create a new test file.
- [ ] Verify dictionaries with even and odd operand counts remain structurally parseable; pair/key semantics are intentionally deferred to execution.
- [ ] Vary nested arrays, procedures, and dictionaries before EOF; assert the innermost unterminated-structure diagnostic and source position.
- [ ] Verify all enclosing composite frames roll back to the failing top-level opener, depth returns to zero, and repeated Parse returns the cached error.
- [ ] Keep production code unchanged unless tests expose a reproducible parser defect.
- [ ] Run gofmt, focused fuzz, `go test ./parser`, `go test ./...`, race, and vet only when execution is available; do not claim unexecuted checks passed.
- [ ] Record CI results independently; CI failures do not block the next increment.

## Completion

- Status: planned; implementation and runtime verification pending.
- Branch: main.
- Test organization: extend the existing parser module test file.
