# Increment 676 — Shared cyclic BOS depth-failure isolation fuzzing

- Date: 2026-12-19
- Branch: `main`
- Status: Planned
- Module: `parser`
- Scope: fuzz depth boundaries and traversal order for deep/shallow roots converging on a shared cyclic BOS subgraph; verify failure cleanup and retry isolation.
- Existing coverage review: deterministic coverage already checks one fixed shared-cycle graph and exact depth boundary. This increment parameterizes the depth limit, caller path marks, source positions, and root traversal order.
- Test placement: extend `parser/parser_test.go`; no additional test file.
- Acceptance criteria:
  - [ ] Add bounded fuzz coverage varying depth boundary and traversal order.
  - [ ] Exercise deep-root failure followed by shallow-root success and deep-root retry.
  - [ ] Exercise shallow-root success followed by deep-root failure/success.
  - [ ] Verify caller-owned path marks survive every success and failure without leaked traversal marks.
  - [ ] Verify stable depth error type/message/position and expected finite cycle materialization.
  - [ ] Keep tests in `parser/parser_test.go`; no production changes unless a defect is exposed.
  - [ ] Update this plan and all development tracking documents.
  - [ ] Record formatting, focused/full tests, fuzz, race, and coverage accurately.
- CI policy: CI failures do not block independent increments.
