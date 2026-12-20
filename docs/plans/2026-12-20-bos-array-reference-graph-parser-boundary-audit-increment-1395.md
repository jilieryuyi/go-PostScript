# Increment 1395 — BOS array-reference graph and Parser materialization boundary audit

Date: 2026-12-20
Branch: `main`
Scope: cross-audit Lexer array-reference record bounds and Parser array materialization, cycle closure, depth and node-budget behavior. Keep any future graph regressions grouped in existing `lexer/lexer_test.go` / `parser/parser_test.go`.

## Findings
- Lexer stores array references as descriptors; it does not recursively expand the graph. This avoids recursion during decoding and permits valid self/mutual cycles.
- Lexer checks 8-byte alignment, record-region bounds, character-data overlap, and overflow-safe range ends. Empty arrays intentionally discard their offset.
- Existing Lexer tests cover all four BOS encodings, self and mutual cycles, shared targets, overlapping ranges, cycle-containing mixed graphs, exact record-region ends, references entering/crossing character data, and empty-array offset semantics.
- Parser independently validates the public/synthetic descriptor payload, rejects negative components and out-of-range intervals using subtraction-based bounds checks, and enforces depth before cycle closure.
- Existing Parser tests cover shared references expanding independently, self/mutual cycles closing as finite leaves, sibling/top-level cycle-path cleanup, empty references at the object-table end, integer-overflow bounds, depth limits, and exact materialization-budget boundaries.
- Cross-checking existing tests and implementation did not establish a missing behavior or a reproducible defect. No duplicate regression test or production change is justified in this increment.

## Checklist
- [x] 1395.1 Audit Lexer array-reference offset alignment, record-region bounds, character-data exclusion, and empty-array semantics.
- [x] 1395.2 Audit Parser descriptor type/metadata validation and overflow-safe offset/length range checks.
- [x] 1395.3 Cross-reference existing Lexer tests for self/mutual cycles, shared/overlapping ranges, all encodings, and exact record boundaries.
- [x] 1395.4 Cross-reference existing Parser tests for independent expansion, cycle closure, path cleanup, depth and materialization budgets.
- [x] 1395.5 Determine whether a new test or production fix is justified; none found, so no source change and no extra test file.
- [x] 1395.6 Reconcile CI run 50601485994: pending/queued test job 156137217178 with no steps; no passing validation claim.
- [x] 1395.7 Archive this audit in the plan, development plan, status, and log.

## Validation limitations
- Local Go execution remains unavailable in this session; targeted/full tests, race, fuzz, vet, gofmt and coverage are not claimed as run.
- CI run 50601485994 remains queued; its job has no execution steps at audit time.
