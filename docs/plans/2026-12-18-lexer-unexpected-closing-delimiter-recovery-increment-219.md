# Lexer unexpected closing delimiter recovery — Increment 219

## Goal

Ensure a stray single `>` or `)` reports a lexical error but advances past the offending byte, allowing a subsequent `Next` call to resume deterministically instead of repeating the same error forever.

## Audit

- `Next` currently returns an error for a single `>` or `)` without advancing the scanner.
- Existing recovery coverage exercises malformed strings, names, numeric values, and binary tokens, but does not cover these two top-level unexpected closing delimiters.
- This is a concrete scanner-stall defect: repeated calls encounter the identical byte and return the identical error indefinitely.

## Checklist

- [x] Inspect existing Lexer scanner/error recovery and test organization.
- [x] Archive this incremental plan before implementation.
- [x] Add `TestLexUnexpectedClosingDelimiterRecovery` to existing `lexer/lexer_test.go` for both delimiters, following token positions, and stable EOF.
- [x] Advance exactly one offending byte in the two error branches; `>>` dictionary delimiter handling remains unchanged.
- [x] Update Lexer coverage notes, development plan, status, and log.
- [x] Inspect CI: Go CI Run 50324065974 / Job 155234197497 and Runner Diagnostic Run 50324065333 / Job 155234194683 failed; both Jobs API responses had null logs URLs and null steps.
- [x] Record local validation as unverified: no Go command output was available for gofmt, focused tests, full tests, or coverage.

## Acceptance

A single `>` and a single `)` each produce one `LexError`, consume only the offending byte, allow the following valid name to be tokenized at the correct byte position, and then reach stable EOF. Paired `>>` dictionary delimiters retain their existing behavior.
