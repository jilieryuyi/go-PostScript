# Increment 791 — Late malformed BOS rollback and parser state isolation

- [x] Inspect current Parser.Parse one-shot behavior and existing malformed BOS graph fuzz coverage.
- [x] Identify uncovered sequence-level case: valid BOS and ASCII composite roots precede a malformed BOS token.
- [ ] Add bounded fuzz coverage to existing `parser/parser_test.go`; no new test file.
- [ ] Vary malformed BOS payload class: invalid top-level count, out-of-range array reference, unsupported object type, invalid scalar payload.
- [ ] Assert Parse returns no partial Program when a later BOS fails.
- [ ] Assert the error points to the malformed BOS token, parser cursor remains at the first failing root, and composite depth is restored.
- [ ] Assert repeated Parse returns the same cached error without changing parser state.
- [ ] Assert a fresh Parser using the valid prefix still parses successfully, proving error state is instance-local.
- [ ] Run gofmt, focused fuzz seeds, `go test ./parser`, `go test ./...`, race, and vet when available; never mark unexecuted checks passed.
- [ ] Record CI result; CI failures do not block development.
- [ ] Mark implementation and validation separately in the plan and status.

## Test organization
Append the fuzz target to `parser/parser_test.go` alongside existing binary-sequence tests. No new test file.

## Scope
Test-only increment unless a reproducible production defect is exposed.