# Increment 3560 — Literal-string escape traceability audit

## Goal
Reconcile the PLRM Third Edition §3.2 parenthesized literal-string escape requirements against existing consolidated Lexer tests, without adding redundant tests.

## Scope and findings
- All 256 possible bytes immediately following a backslash: already covered by TestLexStringEscapesEveryFollowingByte.
- Named escapes, escaped delimiters/backslash, unknown escapes, octal-leading bytes, and physical LF/CR continuation: covered by the same exhaustive test.
- All 512 three-digit octal values: covered by TestLexStringOctalEscapesExhaustive.
- One/two/three/four-digit octal consumption and 0xff boundary: covered by TestLexStringOctalEscapeConsumesAtMostThreeDigits.
- LF/CR/CRLF continuation, CRLF followed by an additional LF, and following-token source positions: covered by TestLexStringLineContinuationPreservesSourcePositions.

## Changes
- Inspected scanString and traced the existing regression tests.
- Compared the existing test inventory with docs/SYNTAX_SUPPORT.md.
- Temporary duplicate test additions were removed; no lasting source/test change and no new file.

## Acceptance
- [x] Existing implementation and tests reviewed.
- [x] 256-byte escape follower domain accounted for.
- [x] Octal domain and digit-count boundaries accounted for.
- [x] Physical line continuation and position boundaries accounted for.
- [x] Redundant tests removed; consolidated Lexer test file preserved.
- [x] CI ignored.

## Status
CLOSED — EXISTING COVERAGE SUFFICIENT FOR THIS AUDIT SCOPE. No new local test result is claimed.

## Next
Continue the PLRM §3.2 inventory and select the next requirement with a demonstrable evidence gap. Prioritize real conformance mismatches over synthetic test-volume growth.
