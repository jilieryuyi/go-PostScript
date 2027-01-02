# Increment 1037 — Concurrent Parse resolver single-flight

Date: 2026-12-20
Implementation commit: `a11d93fa026c8d5e932fdd2717c722b344502f54`
Branch: `main`
Base: `576fb48c116a12344aecf228b7abf8b1db8522fc`

## Goal
Verify that concurrent callers of one Parser share a single cached Parse result and that caller-provided system-name resolver side effects occur once per encoded-name occurrence, not once per caller.

## Scope
- Extend the existing `parser/parser_test.go`; do not create a new test file.
- Construct a parser with two encoded-name tokens and a resolver that records the requested indices.
- Start many Parse callers concurrently against the same Parser.
- Assert every caller receives the identical Program pointer and no error.
- Assert the resolver is invoked exactly once per source occurrence and in token order, including repeated indices.
- Assert resolved literal/executable attributes and final parser cursor/depth.
- No production change unless the regression exposes a defect.

## Checklist
- [x] Inspect existing Parser concurrency tests and resolver behavior.
- [x] Archive this incremental plan before implementation.
- [x] Add `TestParserConcurrentParseResolverSingleFlight` to the existing `parser/parser_test.go`; no new test file.
- [x] Review token payload types, resolver callback ordering, existing `sync`/`reflect` imports, and assertions; no additional imports required.
- [ ] Run gofmt, focused parser tests, full tests, race, and vet when an execution runner is available; do not claim unexecuted checks.
- [x] Inspect GitHub Actions for test commit `a11d93fa026c8d5e932fdd2717c722b344502f54`: Go CI #3115 (`50516476844`) is pending with zero jobs; Runner Diagnostic #2729 (`50516476733`) has one validation job queued with no steps/logs.
