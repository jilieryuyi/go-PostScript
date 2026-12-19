# Increment 885 — Mixed composite and BOS depth boundaries

- [x] Inspect current `main`, parser depth accounting, BOS recursion, and grouped Parser tests.
- [x] Archive this plan before implementation.
- [x] Add a table-driven test for nested Procedure → Dictionary → Array → BOS → BOS-array depth at the exact configured boundary and one level beyond.
- [x] Assert success AST shape and failure error position/message plus full outer cursor/depth rollback.
- [x] Verify resolver callbacks are not invoked when nested materialization exceeds depth during preflight.
- [x] Keep tests in `parser/parser_test.go`.
- [x] Update plan, development plan, status, and log; inspect CI runner diagnostics.

## Completion
Implementation/source assertions: complete. Runtime validation: not executed. CI: see diagnostics.

## CI observation
Go CI run `50477541479` and Runner Diagnostic run `50477541490` failed for implementation commit `9b2c5339823d8575db824024fa51ccbb09bb937a`. Both jobs reported `runner_id=0` and zero steps; no runner started.
