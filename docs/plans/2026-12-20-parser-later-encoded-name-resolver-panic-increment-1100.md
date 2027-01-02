# Increment 1100 — Later top-level EncodedName Resolver panic boundary

## Goal
Verify that a Resolver panic on a later top-level ASCII `EncodedName` does not publish the already materialized earlier AST nodes, does not repeat earlier callback side effects on cached Parse, and leaves the parser at the failing-token boundary.

## Findings
- `Parser.parse()` performs a resolver-free preflight, then materializes the AST with the configured Resolver.
- `parseTokens()` builds a local Program and returns nil on any later object error; the earlier node is therefore not published.
- Existing Increment 1095 covers the analogous later-token failure for separate BOS tokens. Increment 1100 covers the distinct top-level ASCII EncodedName path.
- Existing tests already cover one-token Resolver panic, BOS later-token panic, error caching, and repeated calls; this increment should not duplicate those cases.

## Incremental checklist
- [x] Inspect Parser preflight/materialization flow and existing Resolver panic boundary tests.
- [x] Confirm the top-level ASCII EncodedName sequence is not covered by the BOS later-token regression.
- [x] Archive this plan before changing tests.
- [x] Add one grouped regression to the existing `parser/parser_test.go` with two top-level EncodedName tokens; first callback succeeds, second panics.
- [x] Assert callback order and exact indices, nil Program, original panic payload, failing-token cursor boundary, zero depth, cached error identity, and no repeated callbacks.
- [x] Keep the test in the existing Parser test file; no production code change and no new test file.
- [ ] Recheck Go CI and Runner Diagnostic; inspect logs if a runner starts.
- [ ] Do not claim test success without actual execution logs.

## Implementation state
- Test commit: `b8d0874dce3269310636223cc35fb40f2cb2847a`.
- Added `TestParserResolverPanicOnLaterEncodedNamePreservesFailureBoundary` to existing `parser/parser_test.go`; no production code or new test file.

## Validation state
- Branch: `main`.
- Starting HEAD: `2e322d7fa17e33a9994479d4e853957e1da0fa33`.
- Go CI #3206 (run `50529473239`) remained pending with no jobs.
- Runner Diagnostic #2820 (run `50529472918`) remained queued without execution steps or logs.
- Local Go execution is unavailable through the connected repository operations; all test execution remains unverified.


## Post-commit CI observation
- Go CI #3207: run `50529659735`, pending with an empty Jobs list at recheck.
- Runner Diagnostic #2821: run `50529659745`, validation job `155913067329` queued with no steps or logs.
- Prior Go CI #3206 (run `50529473239`) was cancelled after the new Go test commit superseded it.
- Focused/full tests, race, fuzz, coverage, and vet remain unverified; no pass is claimed.
