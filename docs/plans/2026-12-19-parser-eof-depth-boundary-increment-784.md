# Increment 784 — EOF sentinel and nesting-depth boundary matrix

- [x] Archive this plan before implementation on main.
- [ ] Add fuzz targets to existing `parser/parser_test.go`; do not create a new test file.
- [ ] Cover empty token streams, one EOF, repeated EOF, and ordinary objects followed by repeated EOF; assert stable diagnostics and cursor state.
- [ ] Exercise nested composite depth immediately below, at, and above configured maxDepth; assert successful parse or exact depth error, rollback, and depth restoration.
- [ ] Cover failure in one top-level composite followed by a valid composite in the same token stream; confirm parser-level all-or-nothing behavior and cached error stability.
- [ ] Keep production code unchanged unless a reproducible defect is found.
- [ ] Run gofmt, focused fuzz, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; do not claim unexecuted checks passed.
- [ ] Record CI results independently; CI failures do not block the next increment.

## Completion

- Status: planned; implementation and runtime verification pending.
- Branch: main.
- Test organization: extend the existing parser module test file.
