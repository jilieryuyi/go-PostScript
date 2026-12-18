# Lexer all-byte string escapes — Increment 221

## Goal

Exhaustively verify PostScript parenthesized-string escape behavior for every possible byte immediately following a backslash.

## Audit

- Existing tests cover named escapes, escaped parentheses/backslash, one unknown escape, octal values, line continuations, nested parentheses, and EOF.
- The default escape branch is not verified across the full byte domain. Control bytes, NUL, DEL, and high bytes are represented only by limited samples.
- The scanner contract is byte-oriented: recognized escapes map to their specified control byte; LF and CR are line continuations; octal digits decode as octal; every other escaped byte is emitted literally without the backslash.

## Checklist

- [x] Inspect current scanString, byte advancement, line-ending behavior, and existing string escape tests.
- [x] Archive this incremental plan before implementation.
- [ ] Add an exhaustive 0..255 escaped-byte matrix to existing lexer/lexer_test.go.
- [ ] Verify token kind, decoded bytes, exact source spelling, and source span for every case.
- [ ] Update Lexer coverage notes, development plan, status, and log.
- [ ] Inspect CI diagnostics; CI failure does not block subsequent increments.
- [ ] Run gofmt, focused tests, full tests, and coverage if execution is available; otherwise mark unverified.

## Acceptance

All 256 escaped-byte cases decode according to PostScript string escape rules, without losing arbitrary byte values or corrupting source positions. Existing octal and line-continuation semantics remain unchanged.
