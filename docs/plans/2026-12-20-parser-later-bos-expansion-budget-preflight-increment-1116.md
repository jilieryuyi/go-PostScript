# Increment 1116 — Later BOS expansion-budget preflight before earlier Resolver effects

## Goal
Exercise whole-stream preflight when an earlier BOS is valid and Resolver-backed but a later BOS independently exceeds the reachable materialization-node budget. The later resource-limit error must be discovered before any earlier Resolver callback.

## Scope
- Add one focused regression to existing `parser/parser_test.go`.
- Build the later oversized payload as a compact shared DAG with many expanded paths, using bounded input size.
- No production changes unless the test exposes an implementation defect.
- Assert later BOS source position, zero Resolver calls, nil Program, cursor/depth rollback, and cached error identity.

## Checklist
- [x] Refresh main records, parser implementation, and existing aggregate-budget / later-BOS preflight tests.
- [x] Identify missing combination: later BOS expansion-budget exhaustion, rather than malformed metadata/reference, must suppress an earlier valid BOS Resolver side effect.
- [x] Archive plan before implementation.
- [x] Add focused test to `parser/parser_test.go`.
- [x] Verify preflight reports the later BOS budget error before any Resolver callback.
- [x] Update plan index, status, and log with commit and CI observations.
- [x] Inspect CI jobs/logs; no tests may be marked passed without execution evidence.

## Validation baseline
- Branch: `main`.
- Previous increment test commit: `48c34fc39c2b18e9437244595037a29557b29392`.
- Previous Go CI run `50532914207` (#3222) pending with no jobs; Runner Diagnostic `50532914219` (#2836) queued without steps/log URL.
- No actual test execution evidence was available for Increment 1115.

## Implementation
- Added `TestParseLaterBOSExpansionBudgetFailurePreventsEarlierResolverSideEffects` to existing `parser/parser_test.go`.
- The first BOS contains a valid Resolver-backed encoded name. The later BOS contains a bounded-size shared DAG whose reachable expansion exceeds the materialized-node budget.
- Verifies the later BOS budget error and source position are reported during whole-stream preflight, before any Resolver callback; also asserts nil Program, cursor/depth rollback, and cached error identity.
- Test commit: `4f8218f6af956eaa9fb5d32383b135348f68ba22`.
- No production changes and no new test file.
## CI observation
- Go CI run `50533102928` (#3223): pending with an empty Jobs list.
- Runner Diagnostic run `50533102934` (#2837): queued; validation job `155923853827` has no steps/log URL.
- No executable test output is available. Focused/full tests, race, fuzz, coverage, and vet remain unverified; no pass is claimed.
