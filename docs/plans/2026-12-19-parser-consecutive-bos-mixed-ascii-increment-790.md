# Increment 790 — Consecutive BOS sequences and mixed ASCII composites

- [x] Inspect existing parser BOS materialization, graph-isolation, and source-position tests.
- [x] Select an end-to-end raw-source case not duplicated by existing token-level tests.
- [x] Add a bounded fuzz target to existing `parser/parser_test.go`; no new test file.
- [x] Build consecutive BOS envelopes using big-endian, little-endian, and native-real BOS introducers with single integer records.
- [x] Place an ASCII composite between BOS sequences and verify parsing resumes in source order.
- [x] Assert each BOS materializes independently with its own integer value and exact source span.
- [x] Assert the ASCII composite remains intact and does not merge with adjacent binary sequences.
- [ ] Run gofmt, focused fuzz seeds, `go test ./parser`, `go test ./...`, race, and vet when available; do not claim unexecuted checks passed.
- [x] Record CI result; CI failures do not block development.
- [x] Mark implementation complete and validation pending separately in plan and status.

## Test organization
Append the fuzz target to `parser/parser_test.go` alongside existing BOS source tests. Do not add a new test file.

## Scope
Test-only increment unless the test exposes a reproducible production defect.
## Implementation outcome
- Added `FuzzParseSourceConsecutiveBOSAndASCIIMixedRoots` to existing `parser/parser_test.go`.
- Exercises four consecutive BOS introducers: big-endian, little-endian, native-real big-endian, and native-real little-endian.
- Interleaves an ASCII array between BOS sequences and verifies independent integer values, root order, and exact source spans.
- No new test file and no production code changes.
- Runtime validation (gofmt, fuzz execution, parser/full tests, race, vet) remains pending; no pass claimed.
- CI: Go CI #2625 and Runner Diagnostic #2239 failed for implementation commit `0255c0fde030868ce02118d0f4c26fdbbf1f75e1`. Both job-step queries returned empty arrays; logs were not available in this run. Root cause unknown; CI failure does not block development.
