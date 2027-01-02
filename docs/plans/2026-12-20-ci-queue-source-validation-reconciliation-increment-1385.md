# Increment 1385 — CI queue and source-validation reconciliation

Date: 2026-12-20
Branch: `main`
Scope: Reconcile the latest source-validation workflow after the IEEE 754 midpoint fixture correction.

## Goals

1. Keep the exact source SHA under validation explicit; never substitute a later documentation-only HEAD or an older successful run.
2. Diagnose the previous failed workflow and verify whether its concrete causes were addressed.
3. Avoid repeated source pushes while the workflow uses cancel-in-progress concurrency.
4. Preserve consolidated tests: Lexer tests stay in `lexer/lexer_test.go`; no additional test file.
5. Resume source development only after the current validation reaches a terminal state.

## Incremental checklist

| Item | Work | Status |
|---|---|---|
| 1385.1 | Inspect latest main HEAD and recent source commits | [x] Completed — current HEAD is documentation-only commit `e50e0a0`; latest source-validation target is `9c36ddc9f64fd0ba62f718cd12f3444a65d68d1b`. |
| 1385.2 | Inspect failed CI #3541 jobs and identify concrete failures | [x] Completed — gofmt failed on an extra blank line; Lexer statement coverage was 99.7%; Parser coverage was 100%. Package tests were skipped because formatting failed; Race, Fuzz and Vet steps completed successfully. |
| 1385.3 | Reconcile follow-up source changes and workflow status | [x] Completed — formatting correction and ASCII85 decoder-error-path coverage were committed; exact 752-significant-digit midpoint fixture correction was committed as `9c36ddc`. |
| 1385.4 | Inspect current CI #3550 job allocation and terminal result | [ ] Pending — run `50598974099` is `pending`; its test job is `queued` with no runner steps. |
| 1385.5 | After CI completes, record exact per-step outcome and repair any remaining failure | [ ] Pending — do not claim validation before terminal results. |
| 1385.6 | Resume next planned source increment without cancelling active validation | [ ] Pending — source pushes remain gated on #3550 completion. |

## Current evidence

- Failed run #3541: https://github.com/jilieryuyi/go-PostScript/actions/runs/50596740286
- Current validation run #3550: https://github.com/jilieryuyi/go-PostScript/actions/runs/50598974099
- Validation source SHA: `9c36ddc9f64fd0ba62f718cd12f3444a65d68d1b`.
- #3550 currently has one queued job named `test`; no execution steps are available yet.
- Later commits on `main` are documentation-only and do not change the source SHA being validated.

## Guardrails

- Work directly on `main`; no feature branch.
- Keep all Lexer tests in the existing `lexer/lexer_test.go`.
- Do not start another source-triggering workflow while #3550 is queued/running.
- Do not label cancelled or pending workflows as successful.
- Once #3550 is terminal, inspect failed steps/logs and fix actual causes before advancing.
