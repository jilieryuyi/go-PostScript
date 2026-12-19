# Increment 706 — Atomic token payload late-failure fuzz

Date: 2026-12-19
Branch: main
Status: Planned

## Objective
Broaden malformed atomic-token validation beyond fixed table cases. Exercise a valid top-level prefix followed by an atomic token whose dynamic Value type violates that token kind's payload contract. Verify precise diagnostics and that the parser exposes no partial Program.

## Planned work
- [ ] Archive this incremental plan before implementation.
- [ ] Add one bounded fuzz target to existing `parser/parser_test.go`.
- [ ] Cover Integer, Real, Name, LiteralName, ImmediatelyEvaluatedName, String, Boolean, EncodedName, Null, and Mark invalid payload contracts.
- [ ] Vary the valid prefix, malformed payload dynamic type, and source position.
- [ ] Assert exact positioned SyntaxError, nil Program, cursor at the failing token, depth zero, and cached Parse error identity.
- [ ] Add valid control cases to ensure the fuzz target also exercises correctly typed atomic payloads and execution attributes.
- [ ] Update plan, development plan, status, and log.
- [ ] Keep gofmt/tests/fuzz/race/vet/coverage pending unless actually executed; CI failure does not block development.

## Scope
No production changes unless a reproducible defect appears. Keep parser tests in `parser/parser_test.go`; do not duplicate existing top-level illegal/unknown-token fuzz coverage.
