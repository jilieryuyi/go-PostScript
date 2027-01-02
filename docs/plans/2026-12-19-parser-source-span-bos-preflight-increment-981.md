# Increment 981 — close Parser source-span and BOS preflight validation gaps

- [ ] Reconcile remaining Parser source-span assertions with lexer byte offsets and line/column positions; preserve valid lexer behavior and repair only stale synthetic fixtures.
- [x] Audited BOS preflight against materialization: reachable malformed roots are rejected before resolver side effects; unreachable malformed tail records are ignored.
- [x] Added an unreachable unsupported-Type-99 tail record case to the existing table-driven regression; all Parser tests remain in `parser/parser_test.go`.
- [ ] Verify cursor, depth, cached-error identity, resolver-call count, and caller-owned reference-path marks on both failure and retry paths where applicable.
- [ ] Review the latest Go CI and Runner Diagnostic runs; extract job steps/logs when available, fix actionable formatting/test failures, and distinguish runner failures from code failures.
- [ ] Run focused Parser tests, full repository tests, race, fuzz, Vet, and Lexer/Parser coverage gates when an executable runner is available; record exact results without inferring success from coverage alone.
- [ ] Update DEVELOPMENT_STATUS, DEVELOPMENT_LOG, and this plan incrementally; mark each item complete only with repository or CI evidence.

## Baseline

- Branch: `main`.
- Starting HEAD: `30fe6afa9c3bba8dcc1fde1691570ccce52dc9e2` (increment 980 plan completion update).
- Previous code HEAD: `9dd43291bdc7244beba51af065901c50d582ba15`.
- Parser tests remain consolidated in `parser/parser_test.go`; do not create per-case test files.
- Increment 980 corrected diagnostic glyph expectations, whole-stream missing-EOF expectations, unreachable BOS tail assertions, and shared-cycle/DAG fixtures.

## Evidence-backed progress

- Source review confirmed that `Parser.parse` preflights only declared roots and recursively reachable records with a shared node budget and a nil resolver, then materializes those roots with the configured resolver.
- Existing `TestBOSPreflightRejectsMalformedLaterObjectsBeforeResolverSideEffects` covers malformed reachable roots before resolver calls; `TestParseBinaryObjectSequenceIgnoresUnreachableRecordsDuringPreflight` now additionally covers an unreachable unsupported object type (99).
- Test commit: `842cb79e812e9bd0f219d497c8a9ed0af2001e72`.

## CI baseline

- Go CI Run `50502279522` (#3006): cancelled; no test evidence.
- Runner Diagnostic Run `50502279414` (#2620): queued at last inspection; no steps/logs yet.
- Local Go execution is unavailable in this workflow; no formatting, test, race, fuzz, Vet, or coverage pass is claimed.

## Execution rule

CI failures or unavailable runners must not block independent code/test development. Continue with evidence-backed work, but never mark validation complete without actual command output or a completed CI job.


## CI update

- Test commit `842cb79e812e9bd0f219d497c8a9ed0af2001e72` triggered Go CI Run `50502548361` (#3010) and Runner Diagnostic Run `50502548346` (#2624).
- Both jobs were queued at last inspection; no steps or logs are available yet.
- The earlier diagnostic run `50502279414` (#2620) also remains queued, and Go CI `50502279522` (#3006) is cancelled.
- Validation remains pending; no Go test pass is claimed.
