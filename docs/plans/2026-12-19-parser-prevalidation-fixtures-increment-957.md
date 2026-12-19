# Parser prevalidation fixture normalization — Increment 957

## Evidence

Runner Diagnostic #2513 for commit `87b7acd` still reports early Parser test failures caused by synthetic token fixtures that do not satisfy the Parser's prevalidation contract:
- `TestParseRejectsMalformedStructuralTokenPayloads`: the token under test has a non-zero Start but zero End, so source-span validation fires before malformed payload validation.
- `TestParseTokenStreamBoundaries`: the cursor is expected to advance and unterminated composite diagnostics are expected even when the token stream is missing EOF. Current Parse validates EOF cardinality before parsing and leaves the cursor at zero.
- `TestParseTopLevelFailureKeepsCursorAndCachedErrorStable`: the illegal token has a non-zero Start and zero End, so span validation masks the intended illegal-token error.
- These are deterministic fixture/expectation issues; do not weaken production prevalidation.

## Scope

- Keep working on `main`.
- Correct only the structural-payload, token-stream-boundary, and top-level-illegal-token fixtures in the existing `parser/parser_test.go`.
- Give synthetic non-zero token positions valid zero-width spans where appropriate.
- Align cursor and missing-EOF expectations with the existing prevalidation contract.
- Keep all Parser tests in `parser/parser_test.go`; do not add test files.
- Leave unrelated BOS metadata, resolver, Lexer, and remaining Parser fuzz failures for later increments.

## Checklist

- [x] Archive this plan before implementation.
- [x] Added zero-width End positions to the six malformed structural-token fixtures so payload validation is reached.
- [x] Updated missing-EOF/token-after-EOF cursor expectations to zero and aligned all no-EOF composite cases with the prevalidation diagnostic.
- [x] Added valid source spans to the preceding integer and illegal token so the intended illegal-token diagnostic is reached.
- [ ] Update plan/status/log and inspect the next available CI.

## Acceptance

- These tests reach their intended validation branches.
- Missing EOF and tokens-after-EOF are rejected before Parser traversal, with cursor zero.
- Production validation remains unchanged.
- Tests remain consolidated in the existing Parser test file.
