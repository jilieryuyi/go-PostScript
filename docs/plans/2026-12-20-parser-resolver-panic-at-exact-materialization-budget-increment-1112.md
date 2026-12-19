# Increment 1112 — Resolver panic at exact materialization-budget boundary

## Goal
Cover the interaction between the materialization node budget and Resolver panic rollback. Existing tests independently cover exact budget acceptance/rejection and rollback after a Resolver panic, but the panic case starts far from the budget ceiling. The new test will make the encoded-name node consume the final permitted slot before the Resolver panics, then verify that the node counter and caller-owned cycle-path marks are restored.

## Scope
- Add one focused test to `parser/parser_test.go`; do not create a new test file.
- Exercise `binaryObjectNodeWithResolverBudget` directly, matching existing helper-contract tests.
- No production changes unless the regression exposes a real defect.

## Checklist
- [x] Refresh main, plan/status/log, parser implementation, and relevant budget/panic tests.
- [x] Identify the uncovered cross-product: exact final node slot + Resolver panic + transactional rollback.
- [x] Archive this plan before implementation.
- [ ] Add a focused test that reaches `maxBinaryMaterializedNodes` on the encoded-name node before the Resolver panics.
- [ ] Assert original panic payload, exact callback count/index, budget rollback to entry count, path restoration, and successful independent retry using restored budget.
- [ ] Update development plan/status/log with implementation and CI observations.
- [ ] Inspect CI jobs/logs; do not claim tests passed without execution evidence.

## Validation baseline
- Branch: `main`.
- Increment 1111 test commit: `34e25a219c9747291ddd2f069c26c6d237f69786`.
- Existing relevant coverage: exact materialization boundary, cycle-closure budget rollback, and Resolver-panic budget rollback, but not all three conditions together.
- Latest Go CI observation for Increment 1111: run `50532096962` (#3218) pending without jobs; Runner Diagnostic `50532096740` (#2832) queued without steps/logs.
- Focused/full tests, race, fuzz, coverage, and vet remain unverified until actual execution output is available.

## Implementation
Pending.