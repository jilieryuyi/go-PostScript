# Increment 1239 — VM control-scope failure isolation and Parser coverage recovery

Date: 2026-12-20
Branch: `main`

## CI evidence
- CI #3350 (`50558474018`) is still queued and targets code commit `63cc0286c9a0c0da7512925d938fed2140722703`; main currently also contains documentation commits after that code commit.
- The previous completed Race job reported these VM failures:
  - `TestExitCrossesRepeatAndStoppedToNearestInnerLoop`: `add` received non-numeric operands.
  - `TestNestedStoppedCleanupPreservesOnlyLiveOuterScope`: observer saw pending depth 3, expected 2.
  - `TestNestedStoppedScopesIndependentlyCatchSuccessiveStops`: `add` received non-numeric operands.
  - `TestMixedRepeatStoppedLoopBudgetExhaustionClearsAllScopes`: accumulator was 2, expected 1.
  - `TestInterpreterMixedArrayProcedureExecutionSemantics/array_expansion_uses_detached_execution_snapshot`: undefined name `exec`.
- Lexer and Parser fuzz targets passed in that run; do not infer ordinary test or coverage success from fuzz results.

## Source audit
- Reviewed `vm/execution.go`: execution scopes are represented by Repeat/Loop/Stopped markers; marker completion reschedules Repeat/Loop or pushes false for Stopped.
- Reviewed `vm/operator.go`: `exit` removes the nearest Loop/Repeat marker; `stop` removes the nearest Stopped marker and returns true.
- The failure signatures span operand-stack contents, pending execution depth, loop budget semantics, and executable-array dispatch. Do not weaken assertions or change expected values until each PostScript semantic path is traced and a minimal reproduction confirms the correct behavior.

## Tasks
- [x] Recheck main HEAD and current CI run queue.
- [x] Extract concrete failing VM test names and failure messages from the Race log.
- [x] Audit marker scheduling, marker completion, `exit`, and `stop` implementation.
- [ ] Trace the four nested-control-flow failures to a minimal source-level root cause; fix runtime semantics, not just assertions.
- [ ] Resolve executable-array `exec` dispatch failure and add/adjust regression coverage in existing `vm/vm_test.go`.
- [ ] Inspect CI #3350 once it starts/completes; address all remaining failures.
- [ ] Restore successful ordinary tests and obtain non-zero Parser coverage; target 100.0% Lexer and Parser coverage.
- [ ] Re-run race, all fuzz targets, and vet on latest main.

## Test-file organization
Keep tests grouped in existing `vm/vm_test.go`, `parser/parser_test.go`, and `lexer/lexer_test.go`; do not add per-case test files.

## Status
This increment is an evidence-gathering and root-cause-isolation checkpoint. No VM runtime behavior or expected result was changed because the current log alone does not prove which layer is wrong. CI validation remains pending.
