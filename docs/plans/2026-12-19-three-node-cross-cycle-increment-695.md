# Increment 695 — Three-node cross-cycle depth and retry isolation

Date: 2026-12-19
Branch: main
Status: Implemented; Go validation pending

## Objective
Exercise a three-node directed cycle X→Y→Z→X with branch-specific entry wrappers and a scalar sibling. Validate cycle closure depths from all three cycle nodes, branch entries, and root; repeatedly alternate failed and successful traversals using the same caller path map.

## Completed work
- [x] Added bounded `FuzzBinaryObjectNodeThreeNodeCrossCycleRetryIsolation` to existing `parser/parser_test.go`.
- [x] Constructed valid references: root→A/B/C, A→X, B→P→Y, C→Q→Z, X→[Y, scalar], Y→Z, Z→X.
- [x] Verified failure/success depth boundaries: root 5/6, A 4/5, B 5/6, C 5/6, X 3/4, Y 3/4, Z 3/4.
- [x] Alternated limited-depth failures and successful retries on the same caller-owned path map.
- [x] Verified caller path flags and sentinel entries are restored after every traversal.
- [x] Asserted finite cycle closure at the appropriate node for X/Y/Z entry roots, branch AST shape, scalar payload, and source positions.
- [x] Re-entered wrappers and cycle nodes in a different order to check no global visited-state leakage.
- [x] Kept all tests in `parser/parser_test.go`; no production changes and no extra test file.

## Validation
- [ ] `gofmt -w parser/parser_test.go` — not executed; GitHub file operations do not run Go tools.
- [ ] `go test ./parser` — not executed.
- [ ] `go test ./...` — not executed.
- [ ] Focused fuzzing — not executed.
- [x] Push-workflow lookup for test commit `61ff15833717bcab03f61fc39805eddae215a2d6` returned no workflow runs; no CI pass is claimed.
- CI failure/unavailability does not block independent development.

## Commits
- Plan archive: `17c967b5b48d806ed2f021adcb296d048ef33e71`
- Plan index: `ee935526b5e5aec0febae912af854c93bbcb408d`
- Test implementation: `61ff15833717bcab03f61fc39805eddae215a2d6`
