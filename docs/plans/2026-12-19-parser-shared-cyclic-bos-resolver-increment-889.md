# Increment 889 — shared cyclic BOS subgraphs across roots with Resolver ordering

- [x] Inspect current `main` and existing shared-branch, cycle, and cross-token BOS regressions.
- [x] Archive this increment plan before implementation.
- [ ] Add a regression with two top-level BOS roots sharing the same branch records, encoded system-name leaf, and cycle-closing array record.
- [ ] Verify each root independently expands both shared branches and closes cycles locally.
- [ ] Verify Resolver calls occur depth-first for each branch and repeat for the second root in source order.
- [ ] Verify each root AST has independent nodes and preserves its own token source span.
- [ ] Verify parser cursor/depth after successful parsing.
- [ ] Keep the test in `parser/parser_test.go`; no new test file.
- [ ] Update the development plan, status, and log incrementally.
- [ ] Inspect CI; infrastructure failures do not block development.
- [ ] Run gofmt and Go tests only if a local Go runtime is available; do not claim unexecuted validation.

## Completion
Implementation/source assertions: pending. Runtime validation: pending. CI: pending.
