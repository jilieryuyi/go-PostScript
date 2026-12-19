# Increment 676 — Shared cyclic BOS depth-failure isolation fuzzing

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; execution pending
- Module: `parser`
- Scope: fuzz depth boundaries and traversal order for deep/shallow roots converging on a shared cyclic BOS subgraph; verify failure cleanup and retry isolation.
- Existing coverage review: deterministic coverage already checks one fixed shared-cycle graph and exact depth boundary. This increment parameterizes the depth limit, caller path marks, source positions, and root traversal order.
- Test placement: extend `parser/parser_test.go`; no additional test file.
- Acceptance criteria:
  - [x] Add bounded fuzz coverage varying depth boundary and traversal order.
  - [x] Exercise deep-root failure followed by shallow-root success and deep-root retry.
  - [x] Exercise shallow-root success followed by deep-root failure/success.
  - [x] Verify caller-owned path marks survive every success and failure without leaked traversal marks.
  - [x] Verify stable depth error type/message/position and expected finite cycle materialization.
  - [x] Keep tests in `parser/parser_test.go`; no production changes unless a defect is exposed.
  - [x] Update this plan and all development tracking documents.
  - [x] Record formatting, focused/full tests, fuzz, race, and coverage accurately.
- CI policy: CI failures do not block independent increments.

- Implementation: `parser/parser_test.go`, `FuzzBinaryObjectNodeSharedCycleDepthIsolation`.
- Varies maximum depth (4–6), caller path sentinel, source positions, and deep/shallow traversal order on a shared cyclic BOS graph.
- Verifies depth errors, successful finite cycle expansion, retry behavior, and caller path-map cleanup after each operation.
- Static review found and corrected cycle-shape assertion depth before archiving.
- Test commits: `456a19d4dc3ffb07480695eda3eaa31c8ca0555c`, `b7d111a6cc73c650d158c4bddc8ec2934e701ec4`.
- Local gofmt, focused/full tests, active fuzzing, race testing, and coverage have not been executed; no pass is claimed.

- GitHub Actions for test commit `b7d111a6cc73c650d158c4bddc8ec2934e701ec4`: Runner Diagnostic run 50445772630 and Go CI run 50445772727 failed; both job records expose empty step lists, cause unconfirmed. CI failure does not block independent development.
