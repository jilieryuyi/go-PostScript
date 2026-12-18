# Lexer byte-classifier domain — Increment 223

## Goal

Exhaustively verify the byte-oriented whitespace and delimiter predicates over the complete 0..255 input domain, keeping tests in the existing Lexer test file.

## Audit

- `isWhite` defines the six PostScript scanner whitespace bytes: NUL, HT, LF, FF, CR, and SPACE.
- `isDelimiterOrSpace` extends whitespace with the ten PostScript delimiter bytes: parentheses, angle brackets, square brackets, braces, slash, and percent.
- Existing tests exercise these predicates indirectly through tokenization, but do not assert the complete byte domain.
- These predicates are central to both executable and literal name termination; a false positive can split names, while a false negative can merge syntax.

## Checklist

- [x] Inspect predicate implementations and current delimiter/name tests.
- [x] Archive this incremental plan before implementation.
- [x] Add exhaustive 256-byte matrix assertions to existing `lexer/lexer_test.go`.
- [x] Verify both predicates independently and ensure every non-ASCII byte remains ordinary non-whitespace/non-delimiter data.
- [x] Update Lexer coverage tracking, development plan, status, and log.
- [x] Inspect CI diagnostics; CI failures do not block the next increment.
- [ ] Run gofmt, focused/full tests, and coverage only when executable Go validation is available; otherwise explicitly retain unverified status.

## Acceptance

All 256 byte values match the documented PostScript whitespace and delimiter sets. No production-code change or additional test file is introduced.

- Go CI Run 50325895825 / Job 155240589462 and Runner Diagnostic Run 50325895601 / Job 155240567967 completed with failure; the Jobs API returned empty step arrays and no actionable step-level logs.
- Local Go execution, gofmt, focused/full tests, and coverage remain unverified. CI failure is not interpreted as a test result and does not block Increment 224.
