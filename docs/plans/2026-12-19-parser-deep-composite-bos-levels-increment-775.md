# Increment 775 — Deep mixed-composite BOS level and rollback fuzzing

- [ ] Archive this plan before implementation on main.
- [ ] Add `FuzzParserDeepCompositeBOSLevels` to the existing `parser/parser_test.go`; do not create a new test file.
- [ ] Generate mixed Array, Procedure, and Dictionary nesting with valid BOS tokens inserted at successive levels.
- [ ] Exercise the deepest BOS immediately below the configured maximum depth and exactly at the maximum depth.
- [ ] Assert successful multi-level BOS consumption, or on overflow assert the failing BOS position, nil partial Program, rollback to the outermost composite opener, depth restoration, and cached error identity.
- [ ] Keep production code unchanged unless a reproducible defect is found.
- [ ] Run gofmt, focused fuzz, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; do not claim unexecuted checks passed.
- [ ] Record Actions results independently; CI failures must not block the next increment.

## Completion

- Status: planned.
- Branch: main.
- Runtime verification: pending.
