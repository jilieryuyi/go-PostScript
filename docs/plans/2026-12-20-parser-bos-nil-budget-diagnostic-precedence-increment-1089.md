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
- [ ] Strengthen the existing grouped nil-budget test in `parser/parser_test.go` with table-driven nil-sequence, invalid-index, and valid-sequence cases.
- [ ] Assert exact `SyntaxError.Message` and source position for each case; preserve the single existing test file.
- [ ] Run focused Parser tests and `go test ./...` when a runner is available.
- [ ] Inspect Go CI and Runner Diagnostic jobs/logs; fix only failures supported by fresh evidence.
- [ ] Update this plan and `DEVELOPMENT_STATUS.md` with observed results; do not mark tests passed without execution evidence.

## Validation state
- Baseline Go CI #3193 (run `50527409256`) was pending with no jobs at inspection.
- Runner Diagnostic #2807 (run `50527409265`) had a queued validation job `155906043637`, with no runner assignment or logs.
- CI execution is pending; this is not a test pass.
