# Increment 706 — Atomic token payload late-failure fuzz

Date: 2026-12-19
Branch: main
Status: Implementation complete; validation pending

## Objective
Broaden malformed atomic-token validation beyond fixed table cases. Exercise a valid top-level prefix followed by an atomic token whose dynamic Value type violates that token kind's payload contract. Verify precise diagnostics and that the parser exposes no partial Program.

## Planned work
- [x] Archived this incremental plan before implementation.
- [x] Added bounded `FuzzParserAtomicPayloadLateFailure` to existing `parser/parser_test.go`.
- [x] Covers invalid payload contracts for Integer, Real, Name, LiteralName, ImmediatelyEvaluatedName, String, Boolean, EncodedName, Null, and Mark.
- [x] Varies valid top-level prefix length and generated source positions; malformed payloads exercise each kind's incompatible dynamic type.
- [x] Asserts exact positioned SyntaxError, nil Program, cursor at the failing token, depth zero, and cached Parse error identity.
- [x] Adds valid controls for all atomic kinds and checks Executable attributes.
- [x] Updated plan, development plan, status, and log.
- [ ] Keep gofmt/tests/fuzz/race/vet/coverage pending unless actually executed; CI failure does not block development.

## Scope
No production changes unless a reproducible defect appears. Keep parser tests in `parser/parser_test.go`; do not duplicate existing top-level illegal/unknown-token fuzz coverage.


## Implementation record
- Fuzz test commit: `3b4e900303e914346724229d1177a92650562529`.
- No production changes and no additional test file.
- [ ] gofmt, `go test ./parser`, `go test ./...`, active fuzzing, race, vet, and coverage remain unexecuted; no pass is claimed.
