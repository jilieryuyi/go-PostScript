# Increment 243 — shared nested BOS name resolver occurrences

## Goal
Verify a single BOS system-name object reached through two distinct nested array paths is materialized and resolved independently for each occurrence by the public Parser source API.

## Scope
- Add one end-to-end test to `parser/parser_test.go`; do not create a new test file.
- Build a root Type 9 array with two child Type 9 arrays, both referencing the same Type 3 system-name record.
- Use a stateful resolver to return a different name for each invocation and assert the repeated object index is requested twice in traversal order.
- Verify both nested AST paths contain their own occurrence-specific resolved values and preserve executable semantics.
- Reuse existing Lexer and Parser shared-reference coverage; do not modify production code unless the test demonstrates a defect.
- Update cumulative plan, status, log, and Parser coverage ledger.

## Completion checklist
- [x] Inspect existing resolver repeated-index and nested BOS tests.
- [x] Add shared-object multi-path resolver integration test in the existing Parser test module.
- [x] Archive this increment plan.
- [x] Update cumulative development records.
- [ ] Run gofmt and focused Parser tests.
- [ ] Run `go test ./...`, Race, Vet, and coverage.

## Validation
Runtime validation is pending. GitHub integration can commit source changes but does not provide a local Go execution environment in this task. CI failures are recorded independently and do not block subsequent increments.

## Status
Implementation and documentation archived; runtime validation pending.
