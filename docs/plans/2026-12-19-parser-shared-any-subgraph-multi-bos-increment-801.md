# Increment 801 — Shared []any subgraphs referenced by multiple BOS sequences

- Branch: `main`
- Focus: multiple distinct `*lexer.BinaryObjectSequence` values point to the same mutable `[]any` child graph, and that child graph points back to both BOS sequences.
- Regression shape: a root `[]any` references two BOS sequences; each BOS object points to one shared `[]any`; the shared child contains both BOS references and a self-reference.
- Assertions: one cloned shared child identity is reused from both BOS paths; all BOS back-references resolve to cloned sequences; child self-reference remains cyclic; caller storage is detached; separate clone calls do not share any mutable graph nodes.
- Test organization: one focused test in existing `parser/parser_test.go`; no new test file.
- Production changes only if a concrete defect is exposed.
- Validation: gofmt, focused test, `go test ./parser`, `go test ./...`, race, vet. Do not mark unexecuted checks passed.
- CI failures do not block progress.

## Checklist

- [x] Archive plan before implementation.
- [ ] Add shared-subgraph graph regression in existing parser test file.
- [ ] Review alias identity through both BOS paths and cycle closure.
- [ ] Run formatting and Go validation when a runnable source checkout is available.
- [ ] Record CI outcome and update plan/status.
- [ ] Mark implementation complete separately from runtime validation.
