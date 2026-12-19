# Increment 716 — cross-token BOS AST metadata isolation

Date: 2026-12-19
Branch: main
Status: In progress

## Objective
Strengthen the existing shared cyclic BOS roots fuzz test so independently parsed token roots cannot leak AST Token metadata into one another.

## Audit
- Existing focused and fuzz tests already cover shared BOS backing graphs, overlapping object tables, repeated roots, cyclic expansion, and independent AST Value mutation.
- The existing `FuzzParserSharedCyclicBOSRootsAcrossTokens` does not yet explicitly verify per-root source spans and Token.Text isolation for every materialized descendant.

## Work
- [x] Archive this incremental plan before implementation.
- [ ] Assert all materialized descendants under each BOS root carry that root's exact Start/End positions.
- [ ] Assert descendant Token.Text reflects the shared source object's Value for both roots.
- [ ] Mutate one root's descendant Token metadata and verify the other root and parser snapshot remain unchanged.
- [ ] Update development plan, status, and log.
- [ ] Record actual test/CI status; do not claim unexecuted validation.

## Constraints
- Reuse parser/parser_test.go and FuzzParserSharedCyclicBOSRootsAcrossTokens.
- No new test file; avoid production changes unless a real defect is demonstrated.
