# Increment 1089 — BOS nil-budget diagnostic precedence

## Goal
Make the existing nil materialization-budget guard an explicit, stable Parser contract without adding production complexity or scattering tests.

## Findings
- `binaryObjectNodeWithResolverBudgetDepthImpl` validates sequence presence, reference index, and then the materialization-budget pointer.
- `parser/parser_test.go` already contains a minimal nil-budget assertion, but it only checks that some error is returned.
- The current coverage does not lock down the exact diagnostic or its precedence relative to invalid sequence/reference inputs.

## Incremental checklist
- [x] Inspect the BOS materialization guard and existing nil-budget regression.
- [x] Confirm the missing contract: exact error message and sequence/index validation precedence.
- [x] Archive this plan before modifying tests.
- [x] Strengthen the existing grouped nil-budget test in `parser/parser_test.go` with table-driven nil-sequence, invalid-index, and valid-sequence cases.
- [x] Assert exact `SyntaxError.Message` and source position for each case; preserve the single existing test file.
- [ ] Run focused Parser tests and `go test ./...` when a runner is available.
- [ ] Inspect Go CI and Runner Diagnostic jobs/logs; fix only failures supported by fresh evidence.
- [ ] Update this plan and `DEVELOPMENT_STATUS.md` with observed results; do not mark tests passed without execution evidence.

## Validation state
- Go CI #3194 (run `50527630357`) is pending and currently has no jobs.
- Runner Diagnostic #2808 (run `50527630395`) is queued; validation job `155906725659` has no runner assignment or logs.
- Test commit: `77ae08cf2962cfcd63e213c21e2baffc95e5d50e`.
- CI execution is pending; this is not a test pass.
