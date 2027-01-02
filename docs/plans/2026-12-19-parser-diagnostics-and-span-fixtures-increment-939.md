# Parser diagnostic and malformed-fixture alignment — Increment 939

## Goal

Resolve two deterministic Parser failures from CI without weakening source-span validation: unknown-token diagnostic consistency and mismatched-delimiter fixtures with valid token spans.

## CI evidence

Go CI #2869 showed:
- Unknown token-kind tests expect `unknown token kind N`, while token-stream validation currently returns `unknown token kind: N`.
- Mismatched-closer tests construct synthetic tokens with nonzero Start offsets but zero End offsets, so source-span validation correctly rejects them before delimiter diagnostics can be tested.

## Scope

- Normalize unknown-token diagnostics at the token-stream validation boundary to the parser's existing `unknown token kind N` wording.
- Give the mismatched-delimiter test's synthetic opener, closer, and EOF valid monotonic source spans and coordinates.
- Keep changes in existing `parser/parser.go` and `parser/parser_test.go`; no new test files.

## Checklist

- [x] Inspect latest main and CI failure details.
- [x] Archive plan before implementation.
- [x] Normalize unknown token-kind message in the token-stream validator to match the existing Parser diagnostic format.
- [x] Correct synthetic token spans in mismatched-closer tests so validation reaches delimiter matching.
- [ ] Verify formatting and latest CI result; no test-pass claim without successful execution.
- [x] Update incremental plan/status/log documents.

## Acceptance

Unknown token-kind errors have one stable wording; mismatched-closer tests reach delimiter matching rather than failing precondition span validation. Other Parser/BOS and Lexer failures remain tracked separately.
