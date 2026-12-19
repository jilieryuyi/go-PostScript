# Remove stale unknown-token fuzz cursor variable — Increment 958

## Evidence

CI #2519 (commit `64cbc22`) no longer reports the prior Parser nested-composite source-order, EOF, payload-message, or unknown-token cursor assertion failures. It now reports a Vet diagnostic:
- `parser/parser_test.go:25106:3: failingRootIndex declared and not used`

Increment 957 changed the unknown-token expected cursor to 0 because whole-stream preflight rejects the token before parsing, leaving the old failing-root index variable obsolete.

## Scope

- Remove the unused `failingRootIndex` declaration from `FuzzParserNestedUnknownTokenKindRollback`.
- No production changes.

## Checklist

- [x] Inspect CI #2519 and confirm Increment 957's targeted Parser failures are no longer reported.
- [x] Archive plan before implementation.
- [x] Removed the obsolete `failingRootIndex` local from `FuzzParserNestedUnknownTokenKindRollback`.
- [x] Updated development plan/status/log; CI is triggered by the code commit.

## Acceptance

The Vet unused-variable error is removed; Lexer tests/coverage and Parser coverage gaps remain tracked separately.
