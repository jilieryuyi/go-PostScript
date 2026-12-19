# Remove stale ASCII span fixture variable — Increment 951

## Evidence

CI #2507 (commit `21d9f1f`) no longer reports the prior mixed ASCII/BOS reverse-span, malformed reference Length, or BOS wrapper expectation failures. It does report a Vet/build diagnostic:
- `parser/parser_test.go:26334:3: asciiEnd declared and not used`

Increment 949 changed the composite AST span expectation to the opening delimiter token span, so the old full-composite `asciiEnd` local is now obsolete.

## Scope

- Remove the unused `asciiEnd` local from `FuzzParseSourceConsecutiveBOSAndASCIIMixedRoots`.
- Do not change the source construction or Parser behavior.
- Keep the change in the existing Parser test file.

## Checklist

- [x] Inspect CI #2507 and confirm earlier BOS fixture failures are absent while the unused variable blocks Vet.
- [x] Archive plan before implementation.
- [x] Removed the obsolete `asciiEnd` local after the expected composite span was narrowed to the opening-token span.
- [x] Updated plan/status/log; CI will run against the new code commit.

## Acceptance

The unused-variable Vet error is removed; remaining Lexer/Parser test failures and coverage gaps remain tracked independently.
