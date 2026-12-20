# Increment 1403 — PostScript numeric lexical grammar and range audit

Date: 2026-12-20
Branch: `main`

## Goal
Review numeric token grammar and conversion boundaries against the existing PLRM-oriented regression suite. Distinguish syntax classification from implementation-range errors, and avoid duplicating already exhaustive tests.

## Work plan
- [x] 1403.1 Recheck the pending CI run and queued job before changing source.
- [x] 1403.2 Audit decimal integer grammar, optional signs, leading zeros and int64-to-real promotion.
- [x] 1403.3 Audit real grammar: optional decimal point, exponent forms, malformed exponents and Go-only spellings.
- [x] 1403.4 Audit radix grammar: bases 2–36, unsigned digits, case folding, invalid bases/digits and uint64/two's-complement boundaries.
- [x] 1403.5 Audit IEEE-754 maximum finite, minimum normal, subnormal, signed zero, underflow rounding and overflow.
- [x] 1403.6 Cross-check lexer classification: malformed numeric lookalikes remain names; valid numeric spellings outside supported range produce positioned lexical errors.
- [x] 1403.7 Keep all numeric regression tests consolidated in `lexer/lexer_test.go`.
- [x] 1403.8 No evidence-backed production defect or missing focused regression found; do not add duplicate tests or speculative source changes.
- [ ] 1403.9 Obtain terminal CI execution for the current source target; tests and coverage cannot be marked complete before runner execution.
- [ ] 1403.10 Continue PLRM §3.2 lexical convention review beyond numeric forms, with source citations and test mapping.

## Findings
- Decimal grammar covers signed integers, leading zeros, decimal points with digits on either side or one side, and exponent forms with optional exponent sign.
- Invalid forms such as incomplete exponents, repeated decimal/exponent markers, NaN/Inf, hexadecimal float notation and Go underscore notation are retained as names rather than parsed as PostScript numbers.
- Radix parsing validates an unsigned base prefix in 2..36, validates digits against the base, and interprets the accepted uint64 bit pattern as int64 two's-complement. Prefixes outside the supported base grammar remain names; valid radix values beyond uint64 produce a range diagnostic.
- Decimal integers outside int64 are promoted to float64 when representable. Values beyond float64 range produce a positioned lexical range error.
- Existing tests explicitly cover largest finite float, smallest normal/subnormal, positive and negative zero underflow, half-subnormal ties-to-even, signed subnormal values, and exponent padding/overflow.
- The relevant tests already reside in `lexer/lexer_test.go`; this pass found no concrete gap that warrants a new test or production edit.

## CI
- Source target SHA: `fce6dc93ff06a8261cd721bf88f18bc9795ac796`.
- Run `50602168481`: `pending`; job `156139405877`: `queued`, no executed steps.
- No tests, formatting, coverage, race, fuzz or vet pass is claimed. No local Go execution was available.

## Next step
Continue the PLRM §3.2 lexical convention audit, especially name syntax/escape edge cases and delimiter/whitespace interactions. Keep tests in `lexer/lexer_test.go`; only add tests when the spec-to-test matrix reveals a distinct uncovered behavior. Recheck CI before any source push.
