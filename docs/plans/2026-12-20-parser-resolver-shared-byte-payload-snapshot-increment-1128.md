# Increment 1128 — Resolver-time mutation isolation for shared overlapping byte payloads

- **Branch:** `main`
- **Status:** regression committed; CI and executable test verification pending.
- **Context:** Increment 1127 proves a Resolver cannot rewrite later Token headers through the caller's Token slice. Snapshot tests also prove overlapping byte views are detached and retain shared offsets. The combined integration boundary remains uncovered: a Resolver callback mutating the caller's shared byte backing array while the active parse has not yet emitted later String tokens.
- [x] Add a focused integration regression to the existing `parser/parser_test.go`, near the Resolver/token snapshot mutation tests.
- [x] Construct two String token payloads as partially overlapping views into one caller-owned byte backing array, preceded by an ASCII EncodedName and followed by EOF.
- [x] Mutate the shared caller backing array from the Resolver callback; assert the caller sees the mutation while both AST String payloads retain original bytes.
- [x] Assert the AST payload views still overlap at the same relative slot and are detached from caller storage.
- [x] Assert source order, one Resolver invocation, and cached Parse result stability.
- [ ] Keep tests in `parser/parser_test.go`; no new test file or production change unless a real defect is exposed.
- [ ] Run gofmt, focused parser tests, and full Go tests when executable access is available; do not mark unexecuted tests passed.
- [ ] Recheck current Go CI and Runner Diagnostic jobs/logs.
- [x] Incrementally update `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `DEVELOPMENT_LOG.md`.

- **Test commit:** `1a522d4a6debcc530ee6dfec53a328bd779c0079`.
- No production code changes were needed; this increment composes existing byte-view snapshot guarantees with the Resolver callback execution boundary.
