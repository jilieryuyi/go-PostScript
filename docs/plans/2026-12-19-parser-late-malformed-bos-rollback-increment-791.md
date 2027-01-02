# Increment 791 — Late malformed BOS rollback and parser state isolation

- [x] Inspect current Parser.Parse one-shot behavior and existing malformed BOS graph fuzz coverage.
- [x] Identify uncovered sequence-level case: valid BOS and ASCII composite roots precede a malformed BOS token.
- [x] Add bounded fuzz coverage to existing `parser/parser_test.go`; no new test file.
- [x] Vary malformed BOS payload class: invalid top-level count, out-of-range array reference, unsupported object type, invalid scalar payload.
- [x] Assert Parse returns no partial Program when a later BOS fails.
- [x] Assert the error points to the malformed BOS token, parser cursor remains at the first failing root, and composite depth is restored.
- [x] Assert repeated Parse returns the same cached error without changing parser state.
- [x] Assert a fresh Parser using the valid prefix still parses successfully, proving error state is instance-local.
- [ ] Run gofmt, focused fuzz seeds, `go test ./parser`, `go test ./...`, race, and vet when available; never mark unexecuted checks passed.
- [x] Record CI result; CI failures do not block development.
- [x] Mark implementation complete and validation pending separately in the plan and status.

## Test organization
Append the fuzz target to `parser/parser_test.go` alongside existing binary-sequence tests. No new test file.

## Scope
Test-only increment unless a reproducible production defect is exposed.
## Implementation outcome
- Added `FuzzParserLateMalformedBOSRollsBackProgramAndIsolatesState` to existing `parser/parser_test.go`.
- Covers four malformed BOS classes after a valid BOS root and a valid ASCII array root: invalid top-level count, out-of-range array reference, unsupported object type, and invalid integer payload.
- Verifies no partial Program is published, error position points to the malformed BOS, parser cursor/depth remain stable, repeated Parse returns the cached error, and a fresh Parser parses the valid prefix independently.
- No production code changes and no new test file.
- Runtime validation (gofmt, fuzz execution, parser/full tests, race, vet) remains pending; no pass claimed.
- CI: Go CI #2626 and Runner Diagnostic #2240 failed for implementation commit `c3d52e49febeb9c18babe4e43aea0fbbb428f76d`. Both job-step lists were empty and log retrieval returned BlobNotFound; root cause unknown. CI failure does not block development.
