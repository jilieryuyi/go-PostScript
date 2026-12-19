# Increment 982 — Parser source-span offset boundary matrix

- [x] Expanded the consolidated internal-entrypoint source-span regression to cover negative start offset, negative end offset, and reversed offsets for object, composite, and dictionary entrypoints.
- [x] Asserted diagnostics retain the offending token's Start position and parser cursor/depth remain unchanged for every invalid span.
- [x] Added a zero-width atom-span acceptance case; no line/column monotonicity rule was introduced.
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

## Evidence-backed progress

- Test commits: `922acacc553520cc841dfa7677190c71493dd321` and `6532ae5244dafcfc2ed78041cf1535527ecd4197`.
- The single consolidated test function now covers three invalid offset shapes across all three internal entrypoints (nine cases), plus a valid zero-width span and the existing invalid composite-kind/closing-token guards.
- All changes remain in `parser/parser_test.go`; no additional test file or top-level Parser test function was created.

## CI baseline

- Go CI #3010, Run `50502548361`: queued at last inspection.
- Runner Diagnostic #2624, Run `50502548346`: queued at last inspection.
- Older Runner Diagnostic #2620 remains queued; Go CI #3006 was cancelled.
- No local Go execution is available in this workflow; validation remains unverified.
