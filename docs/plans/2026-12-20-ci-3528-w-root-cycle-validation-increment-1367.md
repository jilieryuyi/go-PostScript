# Increment 1367 — CI #3528 W-rooted BOS cycle validation

Date: 2026-12-20
Branch: `main`
Previous source fix: `3f835d465b4d2554d025c510df02049d4f6c154b`
Validation run: Go CI #3528 / `50591252299`

## Evidence and diagnosis

- CI #3527 (`50590992192`) ran on the preceding source snapshot and failed in the Parser normal and Race suites.
- All four deterministic seeds of `FuzzBinaryObjectNodeSharedNodeDualCycleRetryParity` failed only at the W-rooted retry assertion.
- The W-rooted traversal already has W active; therefore X.Z must close immediately at active W. The old assertion incorrectly expected the full X/Z/W expansion.
- Lexer and Parser statement coverage both reported 100.0%; format, three fuzz jobs, and `go vet ./...` passed in #3527. Those results do not override the failing full and Race suites.
- Commit `3f835d4` changes only the existing assertion in `parser/parser_test.go` to check X.Y -> active X and X.Z -> active W explicitly. No production behavior was changed.

## Incremental plan

| Item | Work | Status |
|---|---|---|
| 1367.1 | Archive this incremental plan before further work | [x] Complete |
| 1367.2 | Inspect #3527 job steps and failure diagnostics | [x] Complete |
| 1367.3 | Review the W-rooted assertion correction in commit `3f835d4` | [x] Complete |
| 1367.4 | Wait for CI #3528 on source commit `3f835d4`; inspect full test, coverage, Race, fuzz, and vet results | [ ] Pending |
| 1367.5 | If #3528 passes, proceed to the next evidence-based Parser gap; if it fails, fix the concrete failure in the existing module test/source file | [ ] Pending |
| 1367.6 | Keep Lexer/Parser tests grouped; retain 100.0% statement-coverage gates | [x] Ongoing constraint |

## Guardrails

- Work only on `main`; do not create feature branches.
- Do not push another source change while #3528 is queued/running because the workflow cancels in-progress runs for the same ref.
- Documentation-only plan/status/log updates are permitted; do not treat them as source validation.
- Do not weaken cycle assertions to make CI green. Validate actual graph shape and retry/path cleanup.
- Claim success only from completed CI steps and artifacts, not from test count or static inspection.

## Current checkpoint

- CI #3528 targets source SHA `3f835d465b4d2554d025c510df02049d4f6c154b`.
- Last observed state: queued; its job had not started, so no result is available yet.
