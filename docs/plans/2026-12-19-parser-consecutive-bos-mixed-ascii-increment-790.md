# Increment 790 — Consecutive BOS sequences and mixed ASCII composites

- [x] Inspect existing parser BOS materialization, graph-isolation, and source-position tests.
- [x] Select an end-to-end raw-source case not duplicated by existing token-level tests.
- [ ] Add a bounded fuzz target to existing `parser/parser_test.go`; no new test file.
- [ ] Build consecutive BOS envelopes using big-endian, little-endian, and native-real BOS introducers with single integer records.
- [ ] Place an ASCII composite between BOS sequences and verify parsing resumes in source order.
- [ ] Assert each BOS materializes independently with its own integer value and exact source span.
- [ ] Assert the ASCII composite remains intact and does not merge with adjacent binary sequences.
- [ ] Run gofmt, focused fuzz seeds, `go test ./parser`, `go test ./...`, race, and vet when available; do not claim unexecuted checks passed.
- [ ] Record CI result; CI failures do not block development.
- [ ] Mark implementation and validation separately in plan and status.

## Test organization
Append the fuzz target to `parser/parser_test.go` alongside existing BOS source tests. Do not add a new test file.

## Scope
Test-only increment unless the test exposes a reproducible production defect.