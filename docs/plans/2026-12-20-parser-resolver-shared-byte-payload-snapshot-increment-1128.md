# Increment 1128 — Resolver-time mutation isolation for shared overlapping byte payloads

- **Branch:** `main`
- **Status:** planned; implementation and CI verification pending.
- **Context:** Increment 1127 proves a Resolver cannot rewrite later Token headers through the caller's Token slice. Snapshot tests also prove overlapping byte views are detached and retain shared offsets. The combined integration boundary remains uncovered: a Resolver callback mutating the caller's shared byte backing array while the active parse has not yet emitted later String tokens.
- [ ] Add a focused integration regression to the existing `parser/parser_test.go`, near the Resolver/token snapshot mutation tests.
- [ ] Construct two String token payloads as partially overlapping views into one caller-owned byte backing array, preceded by an ASCII EncodedName and followed by EOF.
- [ ] Mutate the shared caller backing array from the Resolver callback; assert the caller sees the mutation while both AST String payloads retain original bytes.
- [ ] Assert the AST payload views still overlap at the same relative slot and are detached from caller storage.
- [ ] Assert source order, one Resolver invocation, and cached Parse result stability.
- [ ] Keep tests in `parser/parser_test.go`; no new test file or production change unless a real defect is exposed.
- [ ] Run gofmt, focused parser tests, and full Go tests when executable access is available; do not mark unexecuted tests passed.
- [ ] Recheck current Go CI and Runner Diagnostic jobs/logs.
- [ ] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.
