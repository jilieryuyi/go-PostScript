# Increment 715 — BOS materialized token metadata invariants

Date: 2026-12-19
Branch: main
Status: Completed — implementation committed; execution validation pending

## Objective
Extend arbitrary-token-stream fuzz validation to cover source metadata copied onto every materialized BOS node.

## Audit
- Existing focused tests cover source-span preservation for representative BOS graphs.
- Existing fuzz checks source-span validity and node/value correspondence, but does not assert that every materialized descendant preserves the BOS token's exact source span or the source object's formatted Token.Text.

## Work
- [x] Archive this incremental plan before implementation.
- [x] Assert each materialized BOS node Start/End exactly matches its BOS root token span.
- [x] Assert each materialized BOS node Token.Text equals the parser's canonical formatting of its source BinaryObject.Value.
- [ ] Keep recursive shared-reference and cycle checks intact.
- [x] Updated development plan, status, and log.
- [ ] gofmt, focused fuzz, package/full tests, race, and vet were not executed; no pass is claimed.

## Constraints
- Reuse parser/parser_test.go and FuzzParserArbitraryTokenStreams.
- No new test file and no production changes.
