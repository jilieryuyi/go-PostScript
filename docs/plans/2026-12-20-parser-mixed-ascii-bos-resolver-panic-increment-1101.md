# Increment 1101 — Mixed top-level ASCII/BOS Resolver panic rollback

## Goal
Cover a mixed top-level parse in which an ASCII EncodedName resolves successfully, then a BOS EncodedName Resolver callback panics. Verify Parse does not expose the earlier AST node, caches the failure, and does not repeat callbacks.

## Findings
- Increment 1100 covers a later top-level ASCII EncodedName panic after an earlier ASCII hit.
- Existing BOS panic tests cover failures inside BOS materialization, but do not specifically exercise a prior top-level ASCII Resolver side effect followed by a BOS-root Resolver panic in the same Parse.
- Parser preflight is Resolver-free; final materialization visits top-level tokens in source order. The mixed case verifies that boundary across both representations.

## Incremental checklist
- [x] Inspect parser materialization order and existing ASCII/BOS Resolver panic tests.
- [x] Confirm mixed ASCII-then-BOS top-level ordering is not directly asserted by the existing regression tests.
- [x] Archive this plan before changing tests.
- [x] Add one regression to existing `parser/parser_test.go`: ASCII EncodedName hit followed by a one-root BOS EncodedName panic.
- [x] Assert callback order/indices, nil Program, original panic payload, cursor at BOS token, zero depth, cached error identity, and no repeated callbacks.
- [x] Keep all tests in existing Parser test file; no production code and no new test file.
- [ ] Recheck CI; inspect logs if Runner starts. Do not claim tests passed without execution evidence.

## Implementation state
- Test commit: `2be31f4c7724c732a9c41c07b4102b71292438a4`.
- Added `TestParserMixedTopLevelASCIIBOSResolverPanicRollsBackProgram` to existing `parser/parser_test.go`; no production code or new test file.

## Validation state
- Branch: `main`.
- Starting HEAD: `f36a93d3df1f2cdda739c0793cd27c8bb8997844`.
- Go CI #3207 (run `50529659735`) pending with no jobs.
- Runner Diagnostic #2821 (run `50529659745`) has validation job `155913067329` queued without steps or logs.
- Local Go execution is unavailable through the connected repository operations; all test execution remains unverified.


## Post-commit CI observation
- Go CI #3208: run `50529863730`, pending with an empty Jobs list.
- Runner Diagnostic #2822: run `50529863732`, validation job `155913722826` queued without steps/logs.
- Go CI #3207 was cancelled after this newer test commit superseded it.
- Focused/full tests, race, fuzz, coverage, and vet remain unverified; no pass is claimed.
