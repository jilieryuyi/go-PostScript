# Increment 236 — repeated BOS system-name references at Parser boundary

## Goal
Verify that repeated references to the same BOS system-name index are resolved independently at the public source-to-AST boundary, including a successful empty-name result.

## Planned work
- [ ] Confirm lexer already covers per-object resolver calls and empty-success semantics; avoid duplicating lexer tests.
- [ ] Add one Parser end-to-end test with repeated identical system-name indices represented by Type 3 and Type 6 objects.
- [ ] Make the resolver return an empty name successfully for the first occurrence and a distinct non-empty name for the second.
- [ ] Assert call order/count, exact token kinds and values, and Type 6 execution semantics.
- [ ] Keep the test in `parser/parser_test.go`; no new test file and no production change unless a defect is found.
- [ ] Update plan, development plan/status/log, and Parser coverage notes.
- [ ] Report runtime validation truthfully; do not claim tests passed without execution.

## Acceptance
- Resolver is called independently for both same-index occurrences in source order.
- Empty string with `ok=true` remains a valid resolved name, not an unresolved reference.
- Type 3 empty name is represented as a resolved literal name; Type 6 remains immediately evaluated and non-executable.

## Status
In progress.
