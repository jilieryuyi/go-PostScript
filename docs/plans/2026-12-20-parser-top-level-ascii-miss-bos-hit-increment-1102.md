# Increment 1102 — Top-level ASCII Resolver miss followed by BOS hit

## Goal
Exercise Resolver miss semantics across adjacent top-level representations: an ASCII EncodedName misses (even while returning a non-empty candidate), and a later BOS EncodedName hits. Verify the miss remains encoded and does not interfere with later resolution.

## Findings
- Existing tests cover ASCII Resolver miss in isolation and mixed hit/miss outcomes inside BOS sequences.
- Existing top-level source-order tests cover BOS roots and Resolver ordering, but do not directly assert an ASCII miss followed by a BOS hit across top-level token boundaries.
- `parseObject` preserves the original EncodedSystemName when `found=false`, while continuing to the next token. This regression locks that behavior and the cross-representation callback order.

## Incremental checklist
- [x] Inspect Resolver miss behavior in `parseObject` and existing ASCII/BOS mixed-outcome coverage.
- [x] Confirm no existing regression directly covers top-level ASCII miss followed by a later BOS hit.
- [x] Archive this plan before test changes.
- [x] Add one test to existing `parser/parser_test.go`: ASCII miss returns a non-empty candidate with found=false, then BOS encoded name resolves successfully.
- [x] Assert exact Resolver order/indices, unchanged encoded payload/kind/executable semantics for the miss, resolved BOS AST, successful complete Program, and Parse result caching.
- [x] Keep test colocated in existing Parser test file; no production code or new test file.
- [ ] Recheck CI; inspect logs if Runner starts. Do not claim tests passed without execution evidence.

## Implementation state
- Test commit: `fe5fb88977db86e18c8579e014cd89704c26e8a6`.
- Added `TestParserTopLevelASCIIMissDoesNotBlockLaterBOSHit` to existing `parser/parser_test.go`; no production code or new test file.

## Validation state
- Branch: `main`.
- Starting HEAD: `7503a356065c1d1bcd7d8b8616d59bafa9c80df7`.
- Go CI #3208 (run `50529863730`) pending with no jobs.
- Runner Diagnostic #2822 (run `50529863732`) has validation job `155913722826` queued without steps or logs.
- Test execution remains unverified until an actual runner produces logs.


## Post-commit CI observation
- Go CI #3209: run `50530068778`, pending with an empty Jobs list.
- Runner Diagnostic #2823: run `50530068754`, validation job `155914366049` queued without steps/logs.
- Go CI #3208 was cancelled after this newer test commit superseded it.
- No test/race/fuzz/coverage/vet pass is claimed; test execution remains unverified.
