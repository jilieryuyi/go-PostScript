# Increment 692 — Shared deep-node branches and failure isolation

Date: 2026-12-19
Branch: main
Status: Implemented; Go validation pending

## Objective
Exercise two sibling branches that converge on one shared deep BOS node. Force one branch to exceed maxDepth while the other remains shallow, then retry from alternate roots and verify no traversal-path leakage.

## Completed work
- [x] Added bounded `FuzzBinaryObjectNodeSharedDeepBranchFailureIsolation` to existing `parser/parser_test.go`.
- [x] Constructed root siblings A/B; A→P→X and B→X converge on shared X, which contains a scalar.
- [x] Verified root traversal fails on the deeper A branch at maxDepth 3.
- [x] Reused the same caller path map to traverse shallow B successfully after the failure.
- [x] Retried the complete root at maxDepth 4 and asserted both branches materialize the shared X subtree.
- [x] Traversed A, P, and X as independent roots and checked the shared subtree's AST/value/source-position parity.
- [x] Verified caller-owned false marks and unrelated true/false sentinels remain unchanged after failures and successes.
- [x] Kept all tests in `parser/parser_test.go`; no production-code changes and no new test file.
- [x] Corrected Increment 691's BOS fixture: the previous object array did not contain a valid A object and B root index. Reordered objects to root=0, A=1, scalar=2, B=3, with A→B and B→[A, scalar] contiguous references. This restores the intended root/A/B depth-boundary coverage.

## Validation
- [ ] `gofmt -w parser/parser_test.go` — not executed; GitHub file operations do not run Go tools.
- [ ] `go test ./parser` — not executed.
- [ ] `go test ./...` — not executed.
- [ ] Focused fuzzing — not executed.
- [x] Push-workflow lookup for final test commit `228a78008c4b5f11570df8353e662404299dea65` returned no workflow runs; no CI pass is claimed.
- CI failure/unavailability does not block independent development.

## Commits
- Plan archive: `06dfd53736616ae63f91d23866de7777211d0246`
- Plan index: `20543994720757f080db3815f4915ee0f40af0e0`
- Increment 691 fixture correction and Increment 692 initial test: `524ccd7e5f6a5149e7dcf72281012d80cfbcad36`
- Fixture simplification: `228a78008c4b5f11570df8353e662404299dea65`
