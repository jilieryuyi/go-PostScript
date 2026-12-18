# Increment 235 — mixed BOS system-name resolver outcomes

## Goal
Verify Parser source integration when a resolver resolves some BOS system-name references but misses others in the same object sequence.

## Planned work
- [ ] Audit existing resolved and unresolved source-level tests for mixed-outcome coverage.
- [ ] Add one end-to-end test in `parser/parser_test.go` with resolved Type 3, unresolved Type 3, and resolved Type 6 references.
- [ ] Assert resolver invocation order and exact indices, resolved token/value/execution semantics, and unresolved encoded payload preservation.
- [ ] Keep tests consolidated; no new test file and no production change unless a defect is found.
- [ ] Update plan, development plan/status/log, and Parser coverage notes.
- [ ] Record runtime validation accurately; do not claim tests passed without execution.

## Acceptance
- Resolved and unresolved references coexist correctly in one parsed BOS stream.
- Resolver is called exactly once per eligible reference in source order.
- Type 6 remains immediately evaluated and non-executable in the AST.

## Status
In progress.
