# Increment 1133 — Cross-token shared recursive graph under Resolver mutation

- **Branch:** `main`
- **Status:** planned; implementation and verification pending.
- **Gap:** Increment 1132 verifies mutual recursion and shared BOS identity through multiple payload paths in one BOS token, plus a later token for the nested BOS object. It does not verify that a *second independent top-level BOS sequence* shares the same recursive wrapper graph and remains isolated when the first sequence invokes Resolver.
- [ ] Extend the existing Resolver mutation regression in `parser/parser_test.go`; keep parser tests consolidated.
- [ ] Add a peer BOS token whose payload references the caller-owned sibling wrapper already reachable from the first BOS sequence.
- [ ] Confirm Parser construction clones the peer sequence, wrapper graph, and nested BOS object into the same shared snapshot graph.
- [ ] Let Resolver mutate caller-owned nested BOS data and clear both caller-owned wrappers.
- [ ] Assert the peer token snapshot still points to the cloned shared wrapper graph and cloned nested BOS sequence, not caller storage.
- [ ] Assert Parse still materializes the later nested BOS scalar and returns all expected top-level roots; cached Parse remains stable.
- [ ] Avoid production changes unless a real defect appears; do not add a new test file.
- [ ] Run gofmt, focused parser tests, and full Go tests when executable access is available; do not claim unexecuted tests passed.
- [ ] Recheck current Go CI and Runner Diagnostic jobs/logs.
- [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.
