# Increment 777 — Nested composite syntax-error rollback fuzzing

- [ ] Archive this plan before implementation on main.
- [ ] Add `FuzzParserNestedCompositeErrorRollback` to the existing `parser/parser_test.go`; do not create a new test file.
- [ ] Generate a valid top-level composite prefix followed by a malformed mixed Array, Procedure, and Dictionary nesting chain.
- [ ] Vary the nesting depth, the level at which the malformed closing delimiter appears, and the number of valid child operands before the error.
- [ ] Assert the diagnostic identifies the exact mismatched closing token, no partial Program is returned, and nested error propagation restores the cursor to the failing top-level composite opener while preserving the already-consumed prefix.
- [ ] Assert composite depth returns to zero and repeated Parse returns the same cached error without changing state.
- [ ] Keep production code unchanged unless a reproducible defect is found.
- [ ] Run gofmt, focused fuzz, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; do not claim unexecuted checks passed.
- [ ] Record Actions results independently; CI failures must not block the next increment.

## Completion

- Status: planned.
- Branch: main.
- Runtime verification: pending.
