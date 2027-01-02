# Increment 685 — Shared cycle entered from roots at different depths

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; execution pending
- Module: `parser`
- Goal: verify shared cyclic arrays are expanded consistently when independent roots reach the same cycle at different recursion depths.
- Topology: shallow root enters cycle node A directly; deep root passes through a bridge array before entering A. A and B form a cycle and both reference the same empty array object.
- Test placement: existing `parser/parser_test.go`; no new test file.
- Acceptance:
  - [x] Fuzz the shared empty-array offset over all legal sequence boundaries.
  - [x] Shallow and deep roots reach the same cycle through different depths.
  - [x] Verify finite cycle closure and repeated empty-array siblings.
  - [x] Verify both root traversal orders produce expected trees.
  - [x] Verify caller path marks are restored after each traversal.
  - [x] Verify independent scalar value and source positions.
  - [x] Update plan, development log, and status.
  - [x] Record tests and CI accurately; CI failure does not block development.

- Implementation: `FuzzBinaryObjectNodeSharedCycleDifferentEntryDepths` in `parser/parser_test.go`.
- A shallow root reaches A directly; a second root reaches A through a bridge array. A and B form a cycle; A also contains a fuzzed empty array and scalar sibling.
- Validates finite cycle closure, both traversal orders, caller path restoration, and independent scalar positions.
- No production changes and no additional test file.
- Test commits: `0a69e339bbdc92fbc376db8c08499e31a67b42fb` (initial graph), `5a68b2fb0352ff4ab38f8c9279fa910b3230662e` (graph correction), `5e972a9b80756f487d14d2bf596254c653981def` (empty node placement correction).
- Static source review completed after graph corrections. gofmt, Go tests, active fuzzing, race, vet, and coverage were not executed; no pass is claimed.
