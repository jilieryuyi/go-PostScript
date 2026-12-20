# Increment 1401 — Parser token-stream and structural grammar conformance audit

Date: 2026-12-20
Branch: `main`

## Goal
Continue the parser completeness audit while preserving the latest source-validation target. Do not push source changes while the cancel-in-progress CI run for the latest source SHA remains queued.

## Planned work
- [x] 1401.1 Inspect Parser public entry points, immutable token snapshot behavior and one-shot Parse contract.
- [x] 1401.2 Audit complete token-stream framing: exactly one final EOF, token-kind validity, payload-kind agreement, source spans and coordinate monotonicity.
- [x] 1401.3 Audit array/procedure/dictionary structural parsing, mismatched closers, unterminated composites and depth rollback.
- [x] 1401.4 Audit BOS and homogeneous-number-array integration, nested depth accounting, shared/cyclic references and resolver side-effect preflight.
- [x] 1401.5 Cross-check the existing consolidated parser regression inventory; do not add duplicate tests or split the module test file.
- [ ] 1401.6 Run targeted/full Parser tests and the complete CI matrix on the current source SHA after the queued workflow becomes actionable.
- [x] 1401.7 Archive the audit incrementally in the development plan, status and log.

## Audit findings
- `Parse()` is single-flight via `sync.Once`; token snapshots are detached at construction, including mutable payload graphs.
- `validateTokenStreamSourceOrder` rejects missing/misplaced EOF, unknown kinds, invalid spans/coordinates, malformed atom/structural payloads, overlapping/out-of-order spans and backward source coordinates before parsing.
- Parser structural productions cover top-level objects, arrays, procedures and dictionaries. Dictionary operand count/type remains execution semantics, not a parser syntax restriction.
- Composite parsing checks exact closing delimiters, reports EOF at the next/end position, restores cursor on errors and restores depth on all exits.
- BOS and homogeneous arrays are integrated into composite depth accounting. BOS preflight validates reachable records and depth budgets before resolver callbacks; shared/cyclic references have dedicated regression cases.
- The existing `parser/parser_test.go` already groups extensive tests for framing, source spans, structural delimiters, depth, BOS graph traversal, resolver ordering/panics, token payload validation and snapshot identity.
- Static inspection found no evidence-backed parser defect or missing focused regression in this pass. No production/test change was made.

## CI state and validation
- Latest source-validation target remains `fce6dc93ff06a8261cd721bf88f18bc9795ac796`.
- Run `50602168481` is still pending; job `156139405877` is queued with no executed steps.
- Current `main` HEAD is documentation commit `66127547bcd1e4c6aa29b4ea0f38a39201ac4cba`; no Go source changed during this audit.
- No local Go execution was available. Tests, gofmt, Lexer/Parser 100% statement coverage, race, fuzz and vet remain unverified for the target source SHA.

## Next action
Recheck run `50602168481` before any source push. If it reaches a terminal result, inspect all failed steps and logs. If it remains queued, continue non-mutating conformance audits and avoid source pushes that would cancel the run. Make the next source change only when tied to a specific PLRM rule and a regression that demonstrates the defect.
