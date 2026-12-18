# Increment 240 — shared BOS inline payload references

## Planned work
- [ ] Add a public ParseSource integration test where an inline Type 3 name and a Type 5 string reference the same byte range.
- [ ] Assert each record independently retains its token kind, value, execution semantics, and AST order.
- [ ] Keep the test in `parser/parser_test.go`; make no production change unless this reveals a decoder defect.
- [ ] Update development plan, status, log, and parser coverage.
- [ ] Check Actions and clearly report unexecuted local validation.

## Status
In progress.
