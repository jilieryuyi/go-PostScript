# Increment 1384 — PLRM string literals and comment-boundary audit

Date: 2026-12-20
Branch: `main`
Scope: PostScript Language Reference Manual Third Edition §3.2 lexical syntax for strings, whitespace, comments, and token boundaries.

## Objectives

1. Verify nested parenthesized strings, escaped delimiters, octal escapes, escaped line endings, and unknown escape handling against the PLRM.
2. Verify hexadecimal strings: whitespace set, odd nibble padding, invalid bytes, termination, and error positions.
3. Verify comment termination at CR, LF, CRLF and Form Feed, including adjacent tokens and stable EOF behavior.
4. Check that scanner position accounting remains consistent across mixed line endings and opaque/binary token payloads.
5. Reuse existing module-level tests; keep Lexer regressions in `lexer/lexer_test.go`. Add tests only for uncovered normative behavior or a reproduced bug.

## Incremental checklist

| Item | Work | Status |
|---|---|---|
| 1384.1 | Map string/comment productions and scanner transitions to PLRM | [ ] Pending |
| 1384.2 | Inventory existing tests for nesting, escapes, octal limits, hex strings and comment boundaries | [ ] Pending |
| 1384.3 | Identify uncovered edge cases using a compact boundary matrix | [ ] Pending |
| 1384.4 | Implement only evidence-backed fixes and add regression cases to existing Lexer test file | [ ] Pending |
| 1384.5 | Run Lexer/package tests, race, coverage, fuzz and vet; record exact CI result | [ ] Pending |

## Initial evidence / likely existing coverage

The current consolidated `lexer/lexer_test.go` already contains focused coverage for nested strings, octal escapes, escaped line continuations, every byte following an escape, hexadecimal whitespace and error positions, Form Feed comment termination, CR/LF/CRLF positions, and ASCII85 boundaries. This is an inventory starting point, not a claim that the full audit has passed.

## CI dependency

- Source-validation run #3541 (`50596740286`) for source SHA `3c271215d7bac0bf541776b97cf66fdc3c9ca315` remains queued with its `test` job queued.
- Recheck the exact run and job state before source edits. Do not claim green status based on a prior run.
- Documentation-only plan commits do not run source CI under the current path filters.

## Guardrails

- Continue directly on `main`; do not create feature branches.
- Keep related Lexer tests together in `lexer/lexer_test.go`.
- Prefer a single table-driven boundary test over many narrowly split files.
- No speculative production changes and no duplicate tests.
- Mark each checklist item complete only after its evidence is recorded.
