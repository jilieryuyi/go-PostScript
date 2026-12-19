# Increment 1131 — Resolver isolation for cyclic nested any payloads

- **Branch:** `main`
- **Status:** regression extended and committed; CI and executable test verification pending.
- **Gap:** Increment 1130 covers Resolver mutation of a caller-owned nested `[]any` wrapper and its nested BOS record, but the wrapper is acyclic. The snapshot graph cloner also needs an end-to-end Parser regression for a wrapper that contains both a shared BOS pointer and a self-reference.
- [x] Extend the existing nested-BOS Resolver regression in `parser/parser_test.go`; do not create another test file.
- [x] Make the caller-owned `[]any` wrapper cyclic by retaining the nested BOS sequence in one slot and the wrapper itself in another.
- [x] In the Resolver callback mutate the nested BOS record and clear both caller wrapper slots.
- [x] Assert the Parser snapshot's wrapper remains detached, preserves its self-cycle, and points to the same cloned BOS sequence as the later top-level Token.
- [ ] Assert the later AST retains the original scalar payload, Resolver is called once, and repeated Parse returns the cached Program.
- [x] Keep production code unchanged unless the regression reveals a defect.
- [ ] Run gofmt, focused parser tests, and full Go tests when executable access is available; do not claim unexecuted tests passed.
- [ ] Recheck Increment 1130 Go CI and Runner Diagnostic jobs/logs.
- [x] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.

- **Test commit:** `b63d0723e60c890d8956aa4f78dd77d79076fea1`.
- No production change was needed; the existing snapshot graph clone retains the cyclic container structure.
