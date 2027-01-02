# Increment 1370 — Parser dispatch and preflight audit

Date: 2026-12-20
Branch: `main`
Source under pending CI validation: `3f835d465b4d2554d025c510df02049d4f6c154b`
Latest pending CI: #3528 (`50591252299`)

## CI gate recheck

Run #3528 and job `156105493117` remain queued; no execution steps or logs are available. No newer run supersedes the source SHA. Source changes remain held because the workflow's same-ref concurrency group uses `cancel-in-progress: true`.

## Parser audit

Read-only review of `parser/parser.go` and `parser/parser_test.go`:

- Parser dispatch explicitly handles ASCII array, procedure, dictionary, BOS sequence, homogeneous number array, all supported atom token kinds, unexpected closing delimiters, EOF, illegal tokens, and unknown token kinds.
- BOS handling validates metadata, performs a resolver-free preflight across declared roots with a shared traversal budget, then materializes nodes with the optional resolver.
- Token-stream preflight validates EOF placement, token kind, source spans, coordinates, structural payloads, atom payloads, homogeneous array payloads, and source-order invariants before parsing or resolver side effects.
- Existing parser tests are consolidated in `parser/parser_test.go`; no new test files were created. The current file contains 560 `Test` functions and 2 parser fuzz targets (source-level parser fuzz and arbitrary token-stream fuzz). The test corpus is already extensive; new cases should target evidence-backed missing branches rather than add duplicate coverage.
- This review did not identify a verified defect. No parser source change is justified without a completed CI result or a reproducible failing case.

## Incremental plan

| Item | Work | Status |
|---|---|---|
| 1370.1 | Recheck pending CI run/job and latest-run ordering | [x] Complete |
| 1370.2 | Audit Parser token dispatch and BOS preflight/materialization boundary | [x] Complete |
| 1370.3 | Confirm parser test consolidation and fuzz target organization | [x] Complete |
| 1370.4 | Archive audit and update cumulative development records | [x] Complete |
| 1370.5 | Wait for runner allocation and inspect #3528 logs/results | [ ] Blocked |
| 1370.6 | Add/fix Parser cases only for a reproducible gap or CI failure, in existing `parser/parser_test.go` | [ ] Pending |
| 1370.7 | Reconfirm 100.0% Parser statement coverage and all CI gates | [ ] Pending |

## Guardrails

- Work directly on `main`; no feature branches.
- Do not change source while #3528 remains queued and vulnerable to same-ref cancellation.
- Preserve 100.0% Lexer and Parser statement coverage.
- Do not weaken test, Race, fuzz, or vet gates.
- Do not claim validation until the workflow has completed successfully.
