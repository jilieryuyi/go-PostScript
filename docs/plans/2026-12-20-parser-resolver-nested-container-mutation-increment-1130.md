# Increment 1130 — Resolver mutation isolation for nested shared payload containers

- **Branch:** `main`
- **Status:** planned; implementation and verification pending.
- **Gap:** Existing `TestParserResolverMutationOfNestedBOSPayloadDoesNotChangeLaterTokenSnapshot` mutates a nested BOS object's record through the caller-owned pointer. It does not mutate the caller-owned `[]any` container that holds that same nested BOS reference. The container edge is part of the snapshot graph and should remain stable throughout active Parse.
- [ ] Extend the existing regression in `parser/parser_test.go` rather than create another test file.
- [ ] Give the unreachable BOS record a named caller-owned `[]any` wrapper containing the nested BOS sequence also supplied as a later top-level token.
- [ ] In the first BOS Resolver callback, mutate both the nested caller-owned record and the wrapper's element (replace the caller's pointer with nil).
- [ ] Assert the caller wrapper and record changed, while the Parser snapshot wrapper still points to the cloned nested BOS sequence shared with the later token.
- [ ] Assert later AST materialization uses the original snapshotted value, and resolver/cached Parse behavior remains stable.
- [ ] Keep production code unchanged unless the regression reveals a defect; keep tests in the existing parser module file.
- [ ] Run gofmt, focused parser tests, and full Go tests when executable access is available; do not claim unexecuted tests passed.
- [ ] Recheck Increment 1129 Go CI and Runner Diagnostic jobs/logs.
- [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.
