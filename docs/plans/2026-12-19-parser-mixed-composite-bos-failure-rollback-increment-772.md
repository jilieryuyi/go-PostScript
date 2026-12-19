# Increment 772 — Mixed composite BOS failure rollback fuzzing

- [ ] Archive this plan before implementation on main.
- [ ] Add `FuzzParserMixedCompositeBOSErrorRollback` to the existing `parser/parser_test.go`; keep Parser tests consolidated.
- [ ] Generate mixed nested Array, Procedure, and Dictionary wrappers (at least two distinct composite kinds per case), with valid scalar prefixes.
- [ ] Place a BOS object table inside the innermost wrapper; vary root count/index and a malformed negative or beyond-end Type 9 zero-length reference.
- [ ] Assert nil partial Program, exact BOS SyntaxError/source position, cursor rollback to the outermost composite opener, depth zero, and cached error identity after retry.
- [ ] Keep production code unchanged unless a reproducible parser defect is exposed.
- [ ] Run gofmt, focused fuzz, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; do not claim unexecuted checks passed.
- [ ] Record Actions results independently; CI failures must not block the next increment.

## Completion

- Status: planned.
- Branch: main.
- Runtime verification: pending.
