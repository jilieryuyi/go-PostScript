

### Increment 96 — BOS recursion path successful-exit cleanup

- Extended the existing cleanup test with successful nested expansion and successful two-node cycle closure.
- Both paths must remove only markers introduced by the current call and preserve the caller-owned sentinel.
- Test commit: `482c395e673752dc2d247996666e173a18e5c3ce`; plan: `docs/plans/2026-12-18-parser-coverage-increment-96.md`.
- Test execution and Lexer/Parser coverprofiles remain pending; 100.0% statement coverage is not yet measured or accepted.
