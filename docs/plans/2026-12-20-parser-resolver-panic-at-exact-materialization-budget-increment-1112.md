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
- [x] Add a focused test that reaches `maxBinaryMaterializedNodes` on the encoded-name node before the Resolver panics.
- [x] Assert original panic payload, exact callback count/index, budget rollback to entry count, path restoration, and successful independent retry using restored budget.
- [x] Update development plan/status/log with implementation and CI observations.
- [x] Inspect CI jobs/logs; do not claim tests passed without execution evidence.

## Validation baseline
- Branch: `main`.
- Increment 1111 test commit: `34e25a219c9747291ddd2f069c26c6d237f69786`.
- Existing relevant coverage: exact materialization boundary, cycle-closure budget rollback, and Resolver-panic budget rollback, but not all three conditions together.
- Latest Go CI observation for Increment 1111: run `50532096962` (#3218) pending without jobs; Runner Diagnostic `50532096740` (#2832) queued without steps/logs.
- Focused/full tests, race, fuzz, coverage, and vet remain unverified until actual execution output is available.

## Implementation
- Added `TestBinaryObjectMaterializationBudgetRollsBackAtResolverPanicBoundary` to existing `parser/parser_test.go`.
- The array root, integer child, and encoded-name child consume exactly the remaining three node slots; the Resolver then panics while processing the final permitted node.
- The test asserts the original panic payload, one Resolver call with index 1112, restoration of the initial node counter and caller-owned path mark, then successfully materializes an independent atom using the restored budget.
- Test commit: `e5779ea0ae53f14bae55efcad004d5666e07ee52`.
- No production code changes and no new test file.
## Post-commit CI observation
- Workflow lookup for test commit `e5779ea0ae53f14bae55efcad004d5666e07ee52` currently returned no runs. Check again after docs commits; no executable test output is available.
- Focused/full tests, race, fuzz, coverage, and vet remain unverified; no pass is claimed.

## CI tracking
- Go CI run `50532309307` (#3219): pending; jobs list empty.
- Runner Diagnostic run `50532309334` (#2833): queued; job `155921350667` has no steps/log URL. Fetching its logs returned `BlobNotFound`.
- No executable test output is available. Focused/full tests, race, fuzz, coverage, and vet remain unverified; no pass is claimed.
