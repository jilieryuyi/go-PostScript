# Increment 1103 — Repeated BOS index changes from miss to hit across roots

## Goal
Verify that two top-level BOS tokens sharing the same sequence and EncodedSystemName index invoke the Resolver independently, and that a first miss does not poison a later hit for that same index.

## Findings
- Existing `TestParseSourceWithSystemNameResolverRepeatedIndexIsPerOccurrence` covers repeated indices within one BOS payload, but its first occurrence is a successful empty-name resolution.
- Existing `TestParseSharedBOSSequenceRootsResolveIndependently` covers the same shared sequence across two token roots, but both Resolver calls succeed.
- The combined case—same index across separate top-level roots, first callback returns a non-empty candidate with found=false, second callback returns found=true—is not directly asserted.

## Incremental checklist
- [x] Inspect existing repeated-index and shared-root Resolver tests.
- [x] Confirm no test combines per-root repeated index with miss-then-hit outcomes.
- [x] Archive this plan before test changes.
- [x] Add one regression to existing `parser/parser_test.go` using the same BOS sequence in two top-level token roots.
- [x] Make the first Resolver occurrence miss with a non-empty candidate and the second hit; assert both original index values, callback order, first unresolved EncodedName preservation, second resolved AST, and independent root storage.
- [x] Assert successful Program shape, parser final cursor/depth, cached Parse identity, and no repeated Resolver callbacks.
- [x] Keep test in the existing Parser test file; no production code or new test file.
- [ ] Recheck CI; inspect logs if Runner starts. Do not claim tests passed without execution evidence.

## Implementation state
- Test commit: `182df370fe46437de17073df4a462f1f85fe3730`.
- Added `TestParseSharedBOSRootsRepeatedIndexMissThenHit` to existing `parser/parser_test.go`; no production code or new test file.

## Validation state
- Branch: `main`.
- Starting HEAD: `c32e6e173459ec45d32d246a323f8731624e977d`.
- Go CI #3209 (run `50530068778`) pending with an empty Jobs list.
- Runner Diagnostic #2823 (run `50530068754`) has validation job `155914366049` queued without steps or logs.
- Test execution remains unverified until an actual runner produces logs.


## Post-commit CI observation
- Go CI #3210: run `50530300430`, pending with an empty Jobs list.
- Runner Diagnostic #2824: run `50530300455`, validation job `155915063571` queued without steps/logs.
- Go CI #3209 was cancelled after this newer test commit superseded it.
- No test/race/fuzz/coverage/vet pass is claimed; test execution remains unverified.
