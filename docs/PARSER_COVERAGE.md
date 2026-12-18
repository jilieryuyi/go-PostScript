

### Increment 94 — BOS top-level recursion path isolation

- Added a top-level self-cycle followed by a second top-level reference to the same object-table record.
- The second top-level expansion must not inherit a stale cycle marker from the first.
- Test commit: `d2d28d063b42ae7404f6aef8340bd45b3d7bee9a`; plan: `docs/plans/2026-12-18-parser-coverage-increment-94.md`.
- Test execution and Lexer/Parser coverprofiles remain pending; 100.0% statement coverage is not yet measured or accepted.
