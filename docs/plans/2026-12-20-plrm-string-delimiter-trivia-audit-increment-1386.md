# Increment 1386 — PLRM string, delimiter, and trivia conformance audit

Date: 2026-12-20
Branch: `main`
Scope: ASCII PostScript lexical grammar for strings, names, delimiters, whitespace, comments, and token boundaries.

## Goals

1. Cross-check scanner behavior against PLRM lexical rules for literal strings, escaped line endings, octal escapes, hexadecimal strings, names, delimiters, whitespace, and comments.
2. Distinguish actual grammar gaps from cases already covered by exhaustive byte-class and boundary tests.
3. Verify token spans and deterministic recovery at malformed or adjacent token boundaries.
4. Keep all Lexer regression tests consolidated in `lexer/lexer_test.go`; do not create module-fragment test files.
5. Make production changes only when a reproducible specification mismatch is established.

## Incremental checklist

| Item | Work | Status |
|---|---|---|
| 1386.1 | Inventory current scanner entry points and relevant tests | [x] Completed — reviewed `Next`, `scanWord`, `scanName`, `scanString`, `scanHexString`, `skipSpaceAndComments`, and the existing consolidated tests. |
| 1386.2 | Audit literal-string escapes, octal limits, nested parentheses, and line continuation | [x] Completed — `scanString` matches PLRM 3rd ed. pp. 29–30: nested parentheses, defined escapes, ignored backslash for unknown escapes, CR/LF/CRLF continuation, unescaped newline normalization, and 1–3 octal digits with byte overflow ignored. Existing tests cover each behavior. |
| 1386.3 | Audit hexadecimal strings, name escapes, delimiters, and byte preservation | [x] Completed — `scanHexString` ignores the six PLRM whitespace bytes and pads an odd final nibble with zero; `decodeName` implements `#xx`; delimiter classification matches PLRM table 3.1. Existing tests cover all whitespace, all decoded byte values, malformed escapes, delimiter boundaries, and byte-oriented positions. |
| 1386.4 | Audit whitespace/comment termination and adjacent token boundaries | [x] Completed — `isWhite` matches PLRM table 3.1 (NUL, HT, LF, FF, CR, SP); comments terminate at CR/LF/CRLF/FF and behave as whitespace. Existing tests cover all endings, adjacency, Form Feed, binary introducers, and positions. |
| 1386.5 | Add only missing regression cases to `lexer/lexer_test.go`, or document a no-change result | [x] Completed — no specification mismatch found in the audited scope; existing consolidated regression tests already cover the required cases. No production change or extra test file is justified. |
| 1386.6 | Run package tests, race, coverage, fuzz, vet, and current CI after the active #3550 run is terminal | [ ] Pending — source-triggering validation remains gated by #3550. |

## Initial inventory

- Scanner production file: `lexer/lexer.go` (788 lines).
- Consolidated Lexer tests: `lexer/lexer_test.go` (13,227 lines).
- Existing test families cover strings, octal escapes, line continuations, hex strings, name escapes, delimiters, comments, all-byte classifiers, CR/LF/CRLF/Form Feed, token spans, recovery, and fuzz invariants.
- This is a specification cross-check, not a presumption that additional tests or implementation changes are required.

## Specification references

- Adobe, *PostScript Language Reference*, 3rd ed., §3.2, Table 3.1 and Strings, pp. 27–30: https://www.adobe.com/jp/print/postscript/pdfs/PLRM.pdf
- The PLRM states that comments end at newline or Form Feed; string continuation removes backslash plus CR, LF, or CRLF; ordinary line endings in strings become LF; octal escapes consume one to three digits with high-order overflow ignored; hexadecimal strings ignore whitespace and pad a final odd nibble with zero.

## Guardrails

- Work directly on `main`; no feature branch.
- Keep tests for the Lexer module in `lexer/lexer_test.go`.
- Preserve byte-oriented source offsets and current public token contracts.
- Do not start a source-triggering CI run while #3550 is queued/running.
- Mark an audit complete only after checking PLRM rules against implementation and test evidence.
