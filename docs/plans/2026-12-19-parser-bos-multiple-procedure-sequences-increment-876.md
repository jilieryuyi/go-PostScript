# Increment 876 — Multiple BOS sequences inside one Procedure

- [x] Inspect the latest `main` state and continue from Increment 875.
- [x] Prepare this incremental plan before implementation.
- [x] Extend the existing grouped Parser regression to place two BOS sequences inside one source-level Procedure, separated by ordinary operands.
- [x] Assert depth-first Resolver callback order across both sequences and preserve Type 3/Type 6 name semantics.
- [x] Assert the Procedure AST keeps both BOS arrays as separate ordered children and retains surrounding operands.
- [x] Keep all coverage in `parser/parser_test.go`; do not add a test file.
- [ ] Run `gofmt`, focused Parser tests, and `go test ./...` if a runnable checkout is available; otherwise explicitly record that runtime validation was unavailable.
- [ ] Record CI independently; CI failures do not block the next development increment.

## Completion
Implementation and source-level assertions: complete. Runtime validation: pending. CI: pending.
