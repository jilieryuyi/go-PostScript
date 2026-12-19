# Increment 707 — Atomic token prefix parity expansion

Date: 2026-12-19
Branch: main
Status: Planned

## Objective
Strengthen the existing atomic-payload fuzz target so the valid prefix is not limited to Integer, Real, Name, and Boolean. Exercise all atomic token kinds and their executable/literal semantics before a later malformed atom, and validate the full successful AST when the final atom is valid.

## Planned work
- [ ] Archive this incremental plan before implementation.
- [ ] Extend the existing `FuzzParserAtomicPayloadLateFailure` in `parser/parser_test.go`; do not add another fuzz function for the same failure pattern.
- [ ] Generate bounded valid prefixes from all ten atomic token kinds, including both encoded-name literal states.
- [ ] Assert each successful prefix/final node's token kind, payload, source span, and Executable attribute.
- [ ] Preserve existing late-failure assertions for exact diagnostics, nil Program, cursor/depth, and cached error identity.
- [ ] Update plan, development plan, status, and log.
- [ ] Keep gofmt/tests/fuzz/race/vet/coverage pending unless actually executed; CI failure does not block development.

## Scope
Test-only change. Keep all parser tests in `parser/parser_test.go`. Avoid duplicating Increment 706's top-level malformed atomic payload cases.
