# Increment 898 — Real token finiteness boundary coverage

Date: 2026-12-19
Branch: `main`
Module: `parser`

## Finding
The parser's atom validator rejects NaN and positive/negative infinity for `lexer.Real`, but the grouped malformed-atom regression table currently checks only wrong Go types and nil. This leaves a critical numeric boundary without direct regression coverage.

## Scope
- Extend the existing `TestParseRejectsMalformedAtomPayloads` table with NaN, positive infinity, and negative infinity.
- Add valid finite-boundary cases (largest finite float and signed zero) to ensure the guard is not over-restrictive.
- Keep all cases in `parser/parser_test.go`; no new test file.
- Assert positioned SyntaxError, cursor behavior, and cached error identity for malformed values.

## Acceptance
- [x] Plan archived before implementation.
- [x] NaN and positive/negative infinity added to the malformed-atom table with expected positioned SyntaxError.
- [x] Largest finite float, smallest positive subnormal, positive zero, and negative zero covered as accepted values.
- [x] Existing parser state and cached-error identity assertions remain intact in the extended malformed-atom table.
- [ ] gofmt, focused/full tests and race tests run when Go runtime is available.
- [x] CI result recorded: Go CI run `50479439228` and Runner Diagnostic run `50479439183` failed with `steps=null`; no test output was exposed. This does not block development.

## Completion
- Regression source: **completed**.
- Runtime validation: pending; no test-pass claim until actually executed.
