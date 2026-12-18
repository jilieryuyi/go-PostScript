

## 2026-12-18 — Increment 94: Parser BOS top-level recursion path isolation

- [x] Inspect the shared recursion-path map lifecycle in the BOS top-level loop.
- [x] Add a self-cyclic first top-level record and a second top-level record referencing the same object-table index.
- [x] Assert the second root expands the shared target independently and closes only its nested cycle.
- [x] Keep the regression in the existing Parser test function and file.
- [x] Archive incremental plan, log, status and coverage note.
- [ ] Execute gofmt, focused Parser test and full Go suite.
- [ ] Generate independent Lexer and Parser coverprofiles; 100.0% statement coverage remains unmeasured and unaccepted.
