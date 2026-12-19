# Increment 885 — Mixed composite and BOS depth boundaries

- [x] Inspect current `main`, parser depth accounting, BOS recursion, and grouped Parser tests.
- [x] Archive this plan before implementation.
- [ ] Add a table-driven test for nested Procedure → Dictionary → Array → BOS → BOS-array depth at the exact configured boundary and one level beyond.
- [ ] Assert success AST shape and failure error position/message plus full outer cursor/depth rollback.
- [ ] Verify resolver callbacks are not invoked when nested materialization exceeds depth during preflight.
- [ ] Keep tests in `parser/parser_test.go`.
- [ ] Update plan, development plan, status, and log; inspect CI runner diagnostics.

## Completion
Implementation: pending. Runtime validation: pending. CI: pending.
