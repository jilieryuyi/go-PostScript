# Increment 1390 — Preserve BOS header width in decoded metadata

Date: 2026-12-20
Branch: `main`
Scope: retain the actual BOS header width selected from source bytes, and validate it accurately in Parser.

## Findings
- The Lexer selects the extended header when the first one-byte count is zero. The decoded 16-bit count can still be 1..255.
- `BinaryObjectSequenceData` did not retain the selected header width.
- Parser inferred header width solely from `TopLevelCount > 255`, which misclassified valid small-count extended headers and could accept impossible envelope metadata.

## Incremental checklist
- [x] 1390.1 Confirm Lexer header selection and locate the metadata loss at the Lexer-to-Parser boundary.
- [ ] 1390.2 Add explicit decoded header-width metadata while preserving zero-value compatibility for manually constructed legacy fixtures.
- [ ] 1390.3 Validate explicit 4-byte/8-byte header constraints and declared-size capacity in Parser.
- [ ] 1390.4 Extend existing Lexer/Parser tests in their current module test files; do not create test files.
- [ ] 1390.5 Run targeted and full tests where execution is available; inspect CI for the final source SHA and repair failures.

## Compatibility policy
- Lexer-produced BOS values always carry the actual 4- or 8-byte header width.
- A zero header-width field remains accepted for existing callers that manually construct `BinaryObjectSequenceData`; Parser retains the previous count-based inference only for this legacy zero value.
- An explicit normal header cannot represent more than 255 top-level objects. An explicit extended header may represent counts 1..65535.

## Guardrails
- Main branch only.
- Keep all Lexer BOS tests in `lexer/lexer_test.go` and Parser BOS tests in `parser/parser_test.go`.
- Do not report tests passing until a real test run completes.
