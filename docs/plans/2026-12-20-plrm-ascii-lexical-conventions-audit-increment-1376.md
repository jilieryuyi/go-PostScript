# Increment 1376 — PLRM ASCII lexical-conventions audit

Date: 2026-12-20
Branch: `main`
Prerequisite validation: Increment 1374 source commit `a76429f` remains under CI #3539; queued jobs are not treated as successful.

## Objective

Advance the project's stated goal of complete PostScript language parsing by auditing the ASCII lexical conventions against Adobe *PostScript Language Reference*, Third Edition, §3.2. This increment is a standards-conformance audit, not a Go statement-coverage exercise.

## Scope

- Review whitespace and comment termination, including CR/LF/CRLF and Form Feed.
- Review numeric syntax and radix-number constraints against the grammar, including sign, decimal point, exponent, and integer-to-real overflow behavior.
- Review name syntax, delimiter termination, `#xx` escapes, empty literal names, and immediately evaluated names.
- Review parenthesized strings, nested delimiters, escape handling, octal escapes, and line continuation.
- Review hexadecimal and ASCII85 strings, including whitespace, odd nibble, zero shorthand, partial groups, and malformed endings.
- Review token delimiters, source positions, and EOF/error recovery boundaries.

## Incremental plan

| Item | Work | Status |
|---|---|---|
| 1376.1 | Map each §3.2 lexical production/convention to current implementation and existing test names | [ ] Pending |
| 1376.2 | Identify missing, contradictory, or stale claims in `docs/SYNTAX_SUPPORT.md` | [ ] Pending |
| 1376.3 | For each genuine gap, add a minimal implementation and positive/negative/boundary regression | [ ] Pending |
| 1376.4 | Extend existing `lexer/lexer_test.go`; do not create per-feature test files | [ ] Pending |
| 1376.5 | Keep grammar conformance statuses separate from Go statement coverage | [ ] Pending |
| 1376.6 | Run complete CI on the final source commit; inspect test, Race, both 100.0% coverage gates, all Fuzz jobs and Vet | [ ] Pending |
| 1376.7 | Update syntax matrix and cumulative plan/status/log with evidence and completed checkboxes | [ ] Pending |

## Guardrails

- Work directly on `main`; do not create feature branches.
- Do not push another source commit while #3539 is queued; first obtain the Increment 1374 CI result to avoid cancelling the active validation.
- Do not mark an item conformant based only on an implementation or a Go coverage percentage. Require a PLRM reference, positive/negative/boundary inputs, and passing test evidence.
- Keep Lexer tests in `lexer/lexer_test.go`; avoid test-file proliferation.
- If no implementation gap is found, record the audit evidence rather than adding redundant tests or code.
