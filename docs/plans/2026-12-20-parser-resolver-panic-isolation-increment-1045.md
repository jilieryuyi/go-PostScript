# Increment 1045 — Isolate Resolver panic across Parser instances

Date: 2026-12-20
Branch: `main`

## Goal
Verify that a panic raised by a shared Resolver during one Parser's parse is captured and cached only by that Parser, while another Parser using the same Resolver can complete successfully.

## Scope
- Add a regression in existing `parser/parser_test.go`; no new test file.
- Use one shared Resolver that panics for one index and returns a valid name for another.
- Run both Parser instances concurrently; protect shared test counters with a mutex.
- Assert the panic error retains the original panic value, is cached by identity, and does not poison the other Parser's AST or cache.
- Assert repeated Parse calls do not invoke either Resolver callback again.
- No production change unless a real defect is found.

## Checklist
- [x] Inspect existing Resolver panic caching and shared-Resolver concurrency coverage.
- [x] Archive this plan before implementation.
- [x] Add `TestParsersSharedResolverPanicIsIsolated` to existing `parser/parser_test.go`; no new test file.
- [x] Verify original panic value and error identity remain cached only on the failing Parser, the other Parser retains its resolved AST and cached Program, and each Resolver index is invoked exactly once.
- [ ] Run gofmt, focused/full tests, race, and vet when a Go runner is available.
- [x] Inspect CI for test commit `e14312f7f2b95631197adb7356d955d3ffb1e1de`: Go CI #3131 (`50518452187`) is pending with zero jobs allocated; Runner Diagnostic #2745 (`50518452161`) has one validation job queued without steps/logs.
