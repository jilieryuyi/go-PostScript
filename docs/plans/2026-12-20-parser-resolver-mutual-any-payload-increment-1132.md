# Increment 1132 — Resolver isolation for mutually recursive shared payload containers

- **Branch:** `main`
- **Status:** regression extended and committed; CI and executable test verification pending.
- **Gap:** Increment 1131 covers a self-referential `[]any` wrapper that shares a BOS object with a later Token. It does not cover two distinct caller-owned containers that reference each other and share the same nested BOS object through multiple graph paths.
- [x] Extend the existing nested-BOS Resolver regression in `parser/parser_test.go`; do not create another test file.
- [x] Add a sibling `[]any` container; make the primary wrapper reference the sibling and the sibling reference the primary wrapper, forming a mutual cycle.
- [x] Make both containers retain the same nested BOS pointer, and expose both containers through the first BOS payload graph.
- [x] In the Resolver callback mutate the nested BOS record and clear caller-owned elements in both containers.
- [x] Assert the Parser snapshot preserves both directions of the cycle, shared nested BOS identity, and identity with the later top-level Token.
- [x] Assert later AST materialization retains the original scalar, Resolver runs once, and cached Parse returns the same Program.
- [x] Keep production code unchanged unless the regression reveals a defect; no new test file.
- [ ] Run gofmt, focused parser tests, and full Go tests when executable access is available; do not claim unexecuted tests passed.
- [ ] Recheck Increment 1131 Go CI and Runner Diagnostic jobs/logs.
- [x] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.

- **Test commits:** `13f681396f13b9b23ca973b3cc503850d2fc0c08`, `ad483ad344a1c2bfcbf9745a1cf9751999c4c416`.
- No production change was needed; existing snapshot cloning preserves the mutual recursive graph.
