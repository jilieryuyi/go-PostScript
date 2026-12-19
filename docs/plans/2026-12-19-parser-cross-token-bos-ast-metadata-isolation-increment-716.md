# Increment 716 — cross-token BOS AST metadata isolation

Date: 2026-12-19
Branch: main
Status: Completed — implementation committed; execution validation pending

## Objective
Strengthen the existing shared cyclic BOS roots fuzz test so independently parsed token roots cannot leak AST Token metadata into one another.

## Audit
- Existing focused and fuzz tests already cover shared BOS backing graphs, overlapping object tables, repeated roots, cyclic expansion, and independent AST Value mutation.
- The existing `FuzzParserSharedCyclicBOSRootsAcrossTokens` does not yet explicitly verify per-root source spans and Token.Text isolation for every materialized descendant.

## Work
- [x] Archive this incremental plan before implementation.
- [x] Assert all materialized descendants under each BOS root carry that root's exact Start/End positions.
- [x] Assert descendant Token.Text reflects the shared source object's Value for both roots.
- [x] Mutate one root's descendant Token metadata and verify the other root and parser snapshot remain unchanged.
- [x] Updated development plan, status, and log.
- [ ] gofmt, focused fuzz, package/full tests, race, and vet were not executed; no pass is claimed.

## Constraints
- Reuse parser/parser_test.go and FuzzParserSharedCyclicBOSRootsAcrossTokens.
- No new test file; avoid production changes unless a real defect is demonstrated.
