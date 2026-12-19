# Increment 982 — Parser source-span offset boundary matrix

- [ ] Expand the consolidated internal-entrypoint source-span regression to cover negative start offset, negative end offset, and reversed offsets for object, composite, and dictionary entrypoints.
- [ ] Assert diagnostics retain the offending token's Start position and parser cursor/depth remain unchanged for every invalid span.
- [ ] Preserve acceptance of zero-width spans and do not impose line/column monotonicity unless the Lexer contract explicitly requires it.
- [ ] Keep all Parser tests grouped in `parser/parser_test.go`; do not add a new test file or duplicate test function.
- [ ] Inspect Go CI #3010 and Runner Diagnostic #2624; fix only actionable failures and record exact evidence.
- [ ] Run focused/full tests, race, fuzz, Vet, and Lexer/Parser coverage only when a runner provides real command output; do not infer a pass.
- [ ] Update this plan, DEVELOPMENT_STATUS, and DEVELOPMENT_LOG incrementally.

## Baseline

- Branch: `main`.
- Starting HEAD: `77dd26497f418ce5c41607c03284c31df988318b` (increment 981 documentation archive).
- Latest code change: `842cb79e812e9bd0f219d497c8a9ed0af2001e72`.
- Existing helper `validateTokenSourceSpan` rejects negative Start.Offset, negative End.Offset, and End.Offset < Start.Offset. It does not currently constrain line/column values; preserve that contract absent Lexer evidence.
- Existing consolidated test covers reversed offsets for parseObject, parseComposite, and parseDictionary. Extend that test matrix rather than splitting tests.

## CI baseline

- Go CI #3010, Run `50502548361`: queued at last inspection.
- Runner Diagnostic #2624, Run `50502548346`: queued at last inspection.
- Older Runner Diagnostic #2620 remains queued; Go CI #3006 was cancelled.
- No local Go execution is available in this workflow; validation remains unverified.
