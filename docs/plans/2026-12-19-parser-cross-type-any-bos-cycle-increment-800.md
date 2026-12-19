# Increment 800 — Cross-type cycles between []any and BOS object tables

- Branch: `main`
- Focus: reachable object graphs in which a `[]any` slice references a `*lexer.BinaryObjectSequence`, and BOS object values point back into the same `[]any` backing store.
- Regression: a root `[]any` contains a BOS sequence and an overlapping `[]any` view; the BOS object's value points back to the root slice. Include a nested alias to the same root region.
- Assertions: cloned root and BOS are detached; the back-reference resolves to the cloned root; overlapping views retain shared backing and exact len/cap; repeated references preserve pointer identity; independent clones do not share storage; mutation does not leak to source or sibling clone.
- Test organization: one focused test in existing `parser/parser_test.go`; no new test file.
- Production changes: only if the test exposes a concrete defect.
- Validation: gofmt, focused test, `go test ./parser`, `go test ./...`, race, vet. Do not claim unexecuted checks passed.
- CI failures do not block continued development.

## Checklist

- [x] Archive plan before implementation.
- [ ] Add cross-type graph regression test to existing parser test file.
- [x] Review back-reference identity and overlapping slice header behavior.
- [ ] Run formatting and Go validation; Go 1.23.2 is present but repository source is not checked out locally, so runtime validation was not executed.
- [x] Record CI outcome and update plan/status; no push workflow run was returned for the test commit.
- [x] Mark implementation complete separately from runtime validation.
