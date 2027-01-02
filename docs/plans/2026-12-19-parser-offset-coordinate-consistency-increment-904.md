# Increment 904 — Offset/coordinate consistency

Date: 2026-12-19
Branch: `main`
Module: `parser`

## Finding
The lexer advances columns once per source byte on a line. A CRLF pair consumes two byte offsets but advances the line counter once. Parser currently validates monotonic offsets and monotonic coordinates independently, but accepts impossible same-line offset/column deltas and cross-line deltas shorter than the number of line transitions.

## Scope
- For each token span with complete coordinates, validate the relationship between byte-offset delta and line/column delta.
- For same-line spans, require offset delta to equal column delta.
- For multi-line spans, require byte-offset delta to be at least the line delta; do not assume exact newline byte encodings.
- Apply the same relationship between adjacent token boundaries when both coordinates are complete.
- Preserve zero-width tokens, byte-offset-only positions, and all-zero synthetic positions.
- Add grouped tests for same-line mismatch, too-short cross-line spans, adjacent-boundary mismatch, valid LF/CRLF-compatible spans, and zero-width positions.

## Acceptance
- [x] Plan archived before implementation.
- [x] Token-local offset/coordinate deltas validated.
- [x] Adjacent token boundary deltas validated.
- [x] Synthetic and unspecified metadata compatibility retained.
- [ ] Tests remain grouped in `parser/parser_test.go`.
- [x] CI outcome recorded: Go CI run `50480679601` and Runner Diagnostic run `50480679594` failed with `steps=null`; no test execution logs were exposed.

## Completion
- Production implementation: pending.
- Regression source: pending.
- Runtime validation: pending.
