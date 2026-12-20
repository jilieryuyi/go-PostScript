# Increment 1261 — BOS Type 2 non-finite real Parser rejection

Date: 2026-12-20
Branch: `main`
Status: implementation committed; CI validation pending.

## Evidence and rationale
- `binaryObjectNodeWithResolverBudgetDepthImpl` validates BOS Type 2 real payloads as finite before materializing Real AtomNodes.
- Increment 1260 now verifies the positive finite path for token types 128–131.
- Existing Parser non-finite rejection tests cover homogeneous arrays, but a source-to-AST regression matrix for BOS Type 2 NaN and infinities is not yet present in the reviewed Parser test section.
- This increment closes the complementary negative path without changing production behavior.

## Scope
- Add one table-driven test to the existing `parser/parser_test.go`; no new test file.
- Cover BOS token types 128, 129, 130, and 131 with their appropriate header/payload byte orders.
- Cover positive infinity, negative infinity, and a quiet NaN binary32 payload.
- Require lexing to produce a BOS token, then require Parser to reject it with `*SyntaxError`, the exact diagnostic `binary real object has non-finite payload`, and the BOS source position.
- Keep all existing Type 2 fixed-point scale and finite-real tests intact.

## Validation
- CI #3392 (run ID `50564166129`) targets source commit `c62bf007643e770ea5a3fb82d272f1174f69c538`; its sole `test` job remains queued with no steps at plan creation.
- Do not claim test, coverage, race, fuzz, or vet success until an actual CI job completes.

## Checklist
- [x] Archive this plan before implementation.
- [x] Added `TestParseBOSIEEE754NonFiniteRealSourceToAST` to existing `parser/parser_test.go`.
- [x] Verified `*SyntaxError`, exact diagnostic, and BOS source position for all 12 encoding/pattern combinations.
- [x] Updated plan, status, and development logs with the source commit and current CI state.
- [ ] Inspect CI execution and repair any actionable failures.

## Completion
Source/test implementation committed in `d77d5a8d4f342efacbb79cbd71279fa1f3403b58`. CI #3393 is queued; execution validation remains pending.
