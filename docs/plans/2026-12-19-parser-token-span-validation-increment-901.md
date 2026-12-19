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
- [ ] Malformed spans return positioned SyntaxError before consuming the offending token.
- [ ] Composite failures restore cursor/depth and cache the same error.
- [ ] Zero-valued synthetic spans and valid lexer-produced streams remain accepted.
- [ ] Runtime tests and CI outcomes recorded without blocking on runner failures.

## Completion
- Production implementation: pending.
- Regression source: pending.
- Runtime validation: pending.
