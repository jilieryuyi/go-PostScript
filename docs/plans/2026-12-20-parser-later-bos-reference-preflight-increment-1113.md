# Increment 1113 — Later BOS reachable-reference failure suppresses earlier Resolver callbacks

## Goal
Verify whole-stream preflight reaches into later BOS object graphs before invoking Resolver callbacks from earlier valid BOS tokens. The earlier BOS contains a Resolver-backed encoded name; a later BOS has a reachable array reference outside its object table. The later structural error must win before any Resolver side effect.

## Scope
- Add a single focused regression to existing `parser/parser_test.go`.
- No new test file; no production changes unless a defect is exposed.
- Assert error position/message, zero Resolver calls, nil Program, parser cursor/depth rollback, and cached error identity.

## Checklist
- [x] Refresh main, development records, parser implementation, and nearby whole-stream preflight tests.
- [x] Identify missing case: earlier valid Resolver-backed BOS followed by later BOS with a malformed reachable object reference (not merely malformed token metadata).
- [x] Archive plan before implementation.
- [x] Add regression in `parser/parser_test.go`.
- [x] Assert later reference error preempts earlier Resolver callback, with stable failure/cache state.
- [x] Update plan index, status, and log with commit and CI observations.
- [x] Inspect CI jobs/logs; do not claim tests passed without execution evidence.

## Validation baseline
- Branch: `main`.
- Increment 1112 test commit: `e5779ea0ae53f14bae55efcad004d5666e07ee52`.
- Existing tests cover later BOS metadata failure and malformed later ASCII payload, but not a later BOS whose metadata is valid and whose reachable object graph contains an invalid reference.
- Latest Increment 1112 Go CI run `50532309307` (#3219) pending without jobs; Runner Diagnostic `50532309334` (#2833) queued without steps/logs; log fetch returned `BlobNotFound`.
- Focused/full tests, race, fuzz, coverage, and vet remain unverified.

## Implementation
- Added `TestParseLaterBOSReachableReferenceFailurePreventsEarlierResolverSideEffects` to existing `parser/parser_test.go`.
- The first BOS is valid and contains a Resolver-backed encoded name. The second BOS has valid token metadata but a reachable array reference outside its object table.
- Asserts the later BOS `SyntaxError` and source position, zero Resolver calls, nil Program, parser cursor/depth rollback, and cached error identity.
- Test commit: `2be6b4857ce651a8d1fe1aa06c9429c2c79edb52`.
- No production code changes and no new test file.
## CI observation
- Initial workflow lookup for test commit `2be6b4857ce651a8d1fe1aa06c9429c2c79edb52` returned no runs. Recheck after docs commits; no executable test output is available.
- Focused/full tests, race, fuzz, coverage, and vet remain unverified; no pass is claimed.

## CI follow-up
- Go CI run `50532530664` (#3220): pending; Jobs list empty.
- Runner Diagnostic run `50532530695` (#2834): queued; job `155922052962` has no steps/log URL. No executable test output is available.
- Focused/full tests, race, fuzz, coverage, and vet remain unverified; no pass is claimed.
