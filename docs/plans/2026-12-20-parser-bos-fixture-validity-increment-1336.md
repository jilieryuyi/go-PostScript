# Increment 1336 — Parser BOS fixture validity

Date: 2026-12-20
Target branch: `main`
Base: `6e12ec3d6af0112a56e28255aa359d95bf92c360`

## Evidence

The #3491 diagnostic log showed failures caused by malformed fixtures: records declared as binary Integer (Type 1) carried BOS pointers or `[]any` values. The Parser correctly rejects those payloads. Several tests also tokenized nested BOS nodes with `TopLevelCount == 0`, which is invalid for a top-level BOS token.

## Plan

- [x] Correct the nested-BOS snapshot test's peer root to a valid integer while retaining its wrapper graph in an unreferenced capacity-tail record.
- [x] Correct the transitive overlapping BOS-table fixture: valid reachable integer roots, nonzero top-level counts, and cyclic references retained through capacity-tail containers.
- [x] Correct the mixed byte-alias BOS fixture to use valid reachable integer roots and preserve alias/cycle graphs in capacity-tail payloads.
- [x] Correct the zero-length overlapping `[]any` BOS fixture so the reachable root is a valid integer; the cyclic alias graph remains in the capacity-tail view.
- [ ] Run focused Parser tests and full CI on this exact commit; do not mark validation complete before runner evidence.
- [ ] Investigate the remaining zero-length byte alias propagation failure as a potential clone implementation defect, separately from malformed fixture errors.
- [ ] Continue binary source-position and VM failure reconciliation.

## Files

- `parser/parser_test.go`: existing fixture corrections only; no new test file.
- `docs/plans/2026-12-20-parser-bos-fixture-validity-increment-1336.md`: this archive.
- Development plan/status/log: incrementally updated.
