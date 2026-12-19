# Increment 779 — Nested composite invalid-atom rollback fuzzing

- [x] Archive this plan before implementation on main.
- [ ] Add `FuzzParserNestedCompositeInvalidAtomRollback` to the existing `parser/parser_test.go`; do not create a new test file.
- [ ] Generate a valid top-level prefix followed by mixed nested Array, Procedure, and Dictionary composites containing an atom whose token kind and Value payload disagree.
- [ ] Vary nesting depth, opener rotation, invalid-payload nesting level, and valid operands before the malformed atom.
- [ ] Assert the exact atom-payload diagnostic and source position, nil partial Program, rollback to the failing top-level composite opener while preserving the successful prefix, zero composite depth, and stable cached error identity.
- [ ] Keep production code unchanged unless a reproducible defect is found.
- [ ] Run gofmt, focused fuzz, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; do not claim unexecuted checks passed.
- [ ] Record CI results independently; CI failures do not block the next increment.

## Completion

- Status: planned; implementation and runtime verification pending.
- Branch: main.
- Test organization: extend the existing parser module test file.
