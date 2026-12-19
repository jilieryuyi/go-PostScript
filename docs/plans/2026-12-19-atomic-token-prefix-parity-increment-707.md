# Increment 707 — Atomic token prefix parity expansion

Date: 2026-12-19
Branch: main
Status: Implementation complete; validation pending

## Objective
Strengthen the existing atomic-payload fuzz target so the valid prefix is not limited to Integer, Real, Name, and Boolean. Exercise all atomic token kinds and their executable/literal semantics before a later malformed atom, and validate the full successful AST when the final atom is valid.

## Planned work
- [x] Archived this incremental plan before implementation.
- [x] Extended existing `FuzzParserAtomicPayloadLateFailure` in `parser/parser_test.go`; no duplicate fuzz function added.
- [x] Generates bounded valid prefixes across all ten atomic token kinds, including both encoded-name literal states.
- [x] Asserts each successful prefix/final node's token kind, payload, source span, and Executable attribute.
- [x] Preserved existing late-failure assertions for exact diagnostics, nil Program, cursor/depth, and cached error identity.
- [x] Updated plan, development plan, status, and log.
- [ ] Keep gofmt/tests/fuzz/race/vet/coverage pending unless actually executed; CI failure does not block development.

## Scope
Test-only change. Keep all parser tests in `parser/parser_test.go`. Avoid duplicating Increment 706's top-level malformed atomic payload cases.


## Implementation record
- Test commit: `e9420714dd3e619d1e7af11bd5a57e363256c304`.
- Existing fuzz target expanded; no production changes and no new test file.
- [ ] gofmt, `go test ./parser`, `go test ./...`, active fuzzing, race, vet, and coverage remain unexecuted; no pass is claimed.
