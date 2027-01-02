# Increment 248 — shared nested BOS records from distinct token roots

## Goal
Verify independent BOS token roots that enter a shared nested array graph at different records produce independent AST expansions.

## Scope
- Add one focused regression test to `parser/parser_test.go`.
- Build two overlapping BOS object-table views: the first token enters through an outer array; the second enters directly through the shared nested array record.
- Verify the shared record graph is preserved in the parser snapshot, both AST expansions have the expected shape and values, token source spans remain local, and AST mutations do not cross token boundaries.
- No production changes unless the test exposes a defect.

## Checklist
- [x] Audit cross-token overlapping graph snapshots and per-token cycle tests.
- [x] Identify missing distinct-root shared-nested-record parse scenario.
- [x] Add regression test in existing Parser test file.
- [x] Update cumulative development records.
- [ ] Run gofmt and focused/full Go tests, Race, Vet, and coverage.

## Validation
Runtime validation pending; GitHub integration does not provide local Go execution. CI remains non-blocking and will be checked for an available run.

## Status
Implementation and documentation archived; runtime validation pending.
