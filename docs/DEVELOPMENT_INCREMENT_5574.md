# Development Increment 5574 — correct image-source execution-budget test thresholds

## Evidence

The latest user-provided root `debug.log` confirms the EPS ImageType 1 multiple-data-source 12-bit planar EOF render regression passes (`render 0.167s`, exit 0). The focused VM command reports two failures:

- `TestImageDictionaryProcedureDataSourceHonorsExecutionBudget`: got nil, wanted `ErrExecutionLimit`.
- `TestImageDictionaryProcedureDataSourceBudgetPreservesCallerOperands`: got nil, wanted `ErrExecutionLimit`.

Both tests constructed their execution contexts with a 256-step budget. Their finite PostScript source only needs approximately 32 steps to reach and process the empty data-source result, so a 256-step budget cannot trigger the expected exhaustion.

## Change

Corrected the two test fixtures in `vm/graphics_operator_test.go` to use a 32-step budget. This puts the budget boundary at the image-source continuation after the source procedure has returned its empty string. No production code was changed.

The third focused test, `TestColorImageOperatorPlanarProcedureBudgetFailureRestoresStacks`, passed in the supplied run.

## Validation boundary

The corrected fixture thresholds still require a local rerun. The latest supplied run confirms only the EPS render regression and the planar budget/stack-restoration test; it does not verify the two corrected VM cases or the full VM package.
