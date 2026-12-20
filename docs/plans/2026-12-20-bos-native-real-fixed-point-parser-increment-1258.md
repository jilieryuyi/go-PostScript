# Increment 1258 — BOS native-real fixed-point Parser integration coverage

Date: 2026-12-20
Branch: `main`

## Objective
Close the end-to-end Parser coverage gap found during Increment 1257: BOS Type 2 non-zero fixed-point values are tested through the direct decoder across all four token byte-order/native-real variants, but the source-to-AST scale matrix currently exercises only token types 128 and 129.

## Scope
- Extend the existing `TestParseFixedPointSourceToASTScaleMatrix` in `parser/parser_test.go`.
- Include BOS token types 130 and 131 (native-real variants) for all non-zero fixed-point scales 1..31.
- Preserve BE/LE framing and verify the decoded signed mantissa and exact AST Real value.
- Remove dead width-16 branches from this BOS Type 2 test: Type 2 records use a 32-bit signed mantissa; 16-bit fixed-point coverage belongs to homogeneous number arrays and is already present.
- No production code changes unless the new end-to-end tests reveal a reproducible defect.

## Ordered tasks
- [x] Archive this plan before implementation.
- [x] Confirm direct Lexer decoder tests cover all four BOS variants and scales 1..31.
- [x] Extended the existing Parser test matrix to token types 128, 129, 130, and 131 (all scales 1..31).
- [x] Removed unreachable width-16 branches from the BOS Type 2 Parser test; homogeneous-array width coverage remains in the same existing test function.
- [ ] Run gofmt and focused Parser test (pending CI; local clone/test attempt was blocked because this environment could not resolve github.com).
- [ ] Run full Go tests, coverage, race, fuzz, and vet through CI.
- [x] Inspected Actions: #3387 cancelled; #3388 in progress at last check; #3389 queued after a follow-up test cleanup. No successful run yet.
- [x] Updated root plan/status/log and archived follow-up Increment 1259 with the next concrete Parser integration gap.

## CI baseline
- Go CI #3387 (run ID `50562947703`) remains queued for older source commit `aebaf01b7e94d40dcbede827738e40129925f37d`, with no executed steps.
- The queue is not a pass. A new commit may cause concurrency cancellation; monitor the resulting run and do not claim validation before jobs complete.

## Test organization
Modify the existing `parser/parser_test.go`; do not add a new test file.

## Status
Parser test implementation committed; validation pending. CI #3390 remains queued with zero steps executed. No test pass is claimed.
