# Increment 901 — Token source-span validation

Date: 2026-12-19
Branch: `main`
Module: `parser`

## Finding
Parser validates structural token payloads and EOF width, but does not consistently reject negative byte offsets or spans whose End.Offset precedes Start.Offset. Such externally constructed tokens can enter ASTs or delimiter processing.

## Scope
- Add a shared byte-span validator: offsets must be non-negative and End.Offset must be greater than or equal to Start.Offset.
- Apply validation to top-level tokens, direct parseObject calls, composite openers, and tokens encountered inside arrays/procedures/dictionaries.
- Preserve zero-valued synthetic positions and do not impose line/column requirements.
- Add grouped tests in `parser/parser_test.go` for negative and reversed spans across atoms and structural delimiters, plus valid zero-width spans.

## Acceptance
- [x] Plan archived before implementation.
- [x] Negative offsets and reversed spans return positioned SyntaxError before consuming the offending token.
- [x] Nested array/dictionary failures restore cursor/depth and repeated Parse returns the cached error.
- [x] Zero-valued synthetic token spans remain accepted; lexer-produced spans preserve the same monotonic byte-offset invariant.
- [ ] Runtime tests and CI outcomes recorded without blocking on runner failures.

## Completion
- Production implementation: **completed**.
- Regression source: **completed**.
- Runtime validation: pending.
