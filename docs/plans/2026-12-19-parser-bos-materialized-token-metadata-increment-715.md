# Increment 715 — BOS materialized token metadata invariants

Date: 2026-12-19
Branch: main
Status: In progress

## Objective
Extend arbitrary-token-stream fuzz validation to cover source metadata copied onto every materialized BOS node.

## Audit
- Existing focused tests cover source-span preservation for representative BOS graphs.
- Existing fuzz checks source-span validity and node/value correspondence, but does not assert that every materialized descendant preserves the BOS token's exact source span or the source object's formatted Token.Text.

## Work
- [x] Archive this incremental plan before implementation.
- [ ] Assert each materialized BOS node Start/End exactly matches its BOS root token span.
- [ ] Assert each materialized BOS node Token.Text equals the parser's canonical formatting of its source BinaryObject.Value.
- [ ] Keep recursive shared-reference and cycle checks intact.
- [ ] Update development plan, status, and log.
- [ ] Record actual execution-validation status without claiming unrun tests.

## Constraints
- Reuse parser/parser_test.go and FuzzParserArbitraryTokenStreams.
- No new test file and no production changes.
