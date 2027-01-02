# Increment 247 — overlapping BOS token success/failure isolation

## Goal
Exercise overlapping views of one caller-owned BOS object-table backing across two token occurrences, where the first token is valid and the second contains a malformed record.

## Scope
- Add one regression test to the existing `parser/parser_test.go`.
- Construct two BOS sequences whose object-table slices overlap in capacity and share backing storage.
- Parse the first token successfully, then fail the second token.
- Assert the first AST remains intact, the second error points to the second token, and the cursor remains at the second token across repeated attempts.
- No production changes unless the regression exposes a defect.

## Checklist
- [x] Audit overlapping-table snapshot and parse failure coverage.
- [x] Identify missing sequential success-then-failure integration case.
- [x] Add focused test in the existing Parser test file.
- [x] Update cumulative development records.
- [ ] Run gofmt and focused/full Go tests, Race, Vet, and coverage.

## Validation
Runtime validation pending; GitHub integration does not provide a local Go execution environment. CI is non-blocking and will be checked for an available run.

## Status
Implementation and documentation archived; runtime validation pending.
