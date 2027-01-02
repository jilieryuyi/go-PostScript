# Increment 1372 — Parser input snapshot and alias-preservation audit

Date: 2026-12-20
Branch: `main`
Pending CI: #3528 / run `50591252299`
Source SHA under validation: `3f835d465b4d2554d025c510df02049d4f6c154b`

## CI checkpoint

- Run #3528 remains `queued`; job `156105493117` has no steps or logs.
- Run metadata remains unchanged since `2026-12-20T06:28:22Z`.
- No newer main run supersedes the source SHA. The workflow uses same-ref `cancel-in-progress: true`; no source push was made.

## Input snapshot audit

Read-only review of `prepareTokenSliceClones`, `cloneTokenValueWithSeen`, Parser construction, and the related regression tests.

Verified design properties visible in code and existing tests:

- The constructor takes an immutable snapshot of caller-provided token records and mutable payload graphs before parsing.
- Snapshot traversal recognizes nested `[]any`, `[]byte`, and `*BinaryObjectSequenceData` payloads, including capacity tails.
- Overlapping slice views are collected and merged into sorted backing-storage regions so alias relationships and offsets can be preserved in the detached snapshot.
- Sequence identity and recursive references are tracked to terminate cycles and preserve shared graph identity.
- Resolver callbacks operate on the parser-owned snapshot; tests exercise caller mutation of token records, BOS headers/tables, nested payloads, overlapping views, and cross-token shared roots.
- Existing tests also exercise root-order independence, self/mutual cycles, zero-length views, and transitive overlaps.

The test suite has extensive regression coverage for this machinery. No reproducible defect or missing contract was established by this static pass; no source edit or duplicate test was justified.

## Test organization

All relevant tests remain consolidated in `parser/parser_test.go`. No new test files were created.

## Incremental plan

| Item | Work | Status |
|---|---|---|
| 1372.1 | Recheck #3528 run/job and latest main workflow state | [x] Complete |
| 1372.2 | Audit constructor snapshot traversal and slice-region merging | [x] Complete |
| 1372.3 | Cross-check alias, cycle, capacity-tail, and caller-mutation regression groups | [x] Complete |
| 1372.4 | Archive findings and update cumulative plan/status/log | [x] Complete |
| 1372.5 | Obtain hosted-runner allocation and inspect completed #3528 output | [ ] Blocked |
| 1372.6 | Fix evidence-backed failures without splitting module tests | [ ] Pending |
| 1372.7 | Confirm full CI, Race, fuzz, vet, and 100.0% Lexer/Parser statement coverage | [ ] Pending |

## Guardrails

- Stay on `main`; no feature branches.
- Do not push source while #3528 remains queued under same-ref cancellation.
- Keep Lexer/Parser statement coverage at 100.0%; do not weaken CI gates.
- Do not claim successful validation from static inspection or queued Actions runs.
