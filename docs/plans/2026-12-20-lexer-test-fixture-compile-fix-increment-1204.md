# Increment 1204 — Repair current-main Lexer test compilation and validate current baseline

- Date: 2026-12-20
- Branch: main
- Baseline HEAD: `ea28c3c61e451a59c95cba9130d9ce0652cf4102`
- Current source baseline: `94c3ac935d65a85be86b5f66ad2229230d21f9f6`

## Completed
- [x] Re-query queued, in-progress, and waiting Actions runs. The repository has a backlog (73 queued, 3 in progress in the sampled API response); some old Runner Diagnostic runs have started.
- [x] Retrieve an actual completed diagnostic job log and confirm the old tested SHA `d34b8175da81fabd89e40c5efb8aa80339f9b25a` failed compilation in Lexer and Parser, then continued to report many Object/VM test failures.
- [x] Compare that tested SHA with the current source baseline: current main source is 746 commits ahead, so the Parser compile error and Object/VM failures from the old snapshot must not be attributed to current main without a fresh run.
- [x] Inspect current `parser/parser_test.go` at the reported line; the old Parser syntax error is not present in the current source snapshot.
- [x] Inspect current `lexer/lexer_test.go`; a positional table literal still omits the fourth `index` field: `{145, LiteralName, "add"}`.
- [ ] Fix the current Lexer test fixture by explicitly setting index 0, matching the test's byte stream and resolver table.
- [ ] Trigger current-main canonical CI via the source test commit and monitor the resulting run; collect fresh logs and Lexer/Parser coverage.
- [ ] Fix only failures reproduced on the current main SHA. Keep the 100.0% coverage gate unchanged.

## Acceptance
- The current Lexer test package must compile.
- A fresh current-main run must provide actual test output before Object/VM failures are treated as current defects.
- No claim of passing tests or 100.0% coverage until fresh CI output and profiles confirm it.

## Test organization
Keep Lexer tests in `lexer/lexer_test.go`; do not add a new test file for this one-line fixture correction.

## Next
Increment 1205: inspect the fresh CI run created by the Lexer fixture fix, then address any reproducible current-main compile/test/coverage failures in plan order.
