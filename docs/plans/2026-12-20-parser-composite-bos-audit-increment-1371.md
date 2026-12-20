# Increment 1371 — Parser composite and BOS traversal audit

Date: 2026-12-20
Branch: `main`
Pending CI: #3528 / run `50591252299`
Source SHA under validation: `3f835d465b4d2554d025c510df02049d4f6c154b`

## CI checkpoint

Run #3528 remains `queued`; job `156105493117` has no steps or logs. The run's last update remains `2026-12-20T06:28:22Z`; no newer main-branch run supersedes it. No CI result can be claimed.

## Parser composite and BOS audit

Read-only review of `parseComposite`, `parseDictionary`, and `binaryObjectNodeWithResolverBudgetDepthImpl` found these explicit protections:

- Composite parsing checks opening/closing token consistency, nesting depth, mismatched delimiters, EOF, and rolls the cursor back on failure.
- Dictionary parsing preserves operand order and intentionally leaves key/value pairing and semantic validation to execution.
- BOS records validate per-type payload and length metadata before resolver callbacks.
- BOS array references reject negative and out-of-range spans using subtraction-based bounds checks.
- Cycle-closing array references still enforce depth limits; traversal uses a path-local cycle map and a shared materialization budget.
- Preflight is resolver-free; caller-controlled resolver callbacks occur only after record validation.
- No reproducible defect was found in this review. No source edits or speculative tests were made.

## Test organization

Parser tests remain in `parser/parser_test.go`; module tests remain grouped in their existing files. No additional test file was added.

## Incremental plan

| Item | Work | Status |
|---|---|---|
| 1371.1 | Recheck #3528 and job execution state | [x] Complete |
| 1371.2 | Audit ASCII composite/dictionary cursor rollback and delimiter handling | [x] Complete |
| 1371.3 | Audit BOS record validation, reference bounds, cycle/depth and budget behavior | [x] Complete |
| 1371.4 | Archive findings and update cumulative plan/status/log | [x] Complete |
| 1371.5 | Obtain runner allocation and inspect completed #3528 logs | [ ] Blocked |
| 1371.6 | Fix evidence-backed Parser regressions in existing `parser/parser_test.go` | [ ] Pending |
| 1371.7 | Confirm 100.0% Lexer/Parser statement coverage and all CI gates | [ ] Pending |

## Guardrails

- Continue directly on `main`; no feature branches.
- Do not push source while #3528 is queued under same-ref `cancel-in-progress: true`.
- Preserve 100.0% Lexer and Parser statement coverage and all CI checks.
- Never infer a pass from a queued run or documentation-only commit.
