# Increment 778 — Nested composite EOF rollback fuzzing

- [x] Archive this plan before implementation on main.
- [ ] Add `FuzzParserNestedCompositeEOFRollback` to the existing `parser/parser_test.go`; do not create a new test file.
- [ ] Generate heterogeneous nested Array, Procedure, and Dictionary openers with a terminal EOF and no closing delimiter.
- [ ] Vary nesting depth, opener rotation, and valid operands at each nesting level.
- [ ] Assert the innermost expected-closing diagnostic and exact EOF position, nil partial Program, rollback to the failing top-level composite opener, preservation of a valid preceding prefix, depth restoration, and cached error identity.
- [ ] Keep production code unchanged unless a reproducible defect is found.
- [ ] Run gofmt, focused fuzz, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; do not claim unexecuted checks passed.
- [x] Record CI failures independently; they do not block the next increment.

## Completion

- Status: planned; implementation and runtime verification pending.
- Branch: main.
- Test organization: extend the existing parser module test file.
