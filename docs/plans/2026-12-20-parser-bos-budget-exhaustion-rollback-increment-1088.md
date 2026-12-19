## Increment 1088 — BOS budget exhaustion rollback boundary

- [x] Inspect current root-level budget transaction and exact-boundary/cycle-closure tests.
- [x] Identify missing failure class: a later child hits the materialization node limit after earlier siblings consumed the remaining budget.
- [x] Archive the incremental plan before test changes.
- [ ] Add a regression test starting at `maxBinaryMaterializedNodes-2`: root plus first child consume the remaining two slots; second child fails at the limit.
- [ ] Assert the failed root restores the exact entry budget and caller path marks.
- [ ] Reuse the restored budget for a valid independent root and assert it succeeds.
- [ ] Keep the test in parser/parser_test.go; no new test file.
- [ ] Run focused and full Go tests when a runner is available; record only observed results.
- [ ] Inspect Actions jobs/logs and repair concrete failures; Go CI #3193 is pending without jobs and Runner Diagnostic #2807 is queued without a runner.