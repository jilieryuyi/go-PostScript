# Increment 783 — Composite delimiter mismatch and consecutive composites

- [x] Archive this plan before implementation on main.
- [ ] Add fuzz coverage to existing `parser/parser_test.go`; do not create a new test file.
- [ ] Generate mismatched closing delimiters inside nested Array, Procedure, and Dictionary structures; assert deterministic error text and offending-token position.
- [ ] Verify mismatched closures roll back to the top-level opener, restore depth to zero, return no partial Program, and cache the same error.
- [ ] Generate adjacent empty and non-empty composites across all three composite kinds and verify their top-level order and node kinds.
- [ ] Keep production code unchanged unless a reproducible defect is found.
- [ ] Run gofmt, focused fuzz, `go test ./parser`, `go test ./...`, race, and vet when a runnable Go environment is available; do not claim unexecuted checks passed.
- [ ] Record CI results independently; CI failures do not block the next increment.

## Completion

- Status: planned; implementation and runtime verification pending.
- Branch: main.
- Test organization: extend the existing parser module test file.
