# Increment 714 — BOS and homogeneous array AST value fidelity

Date: 2026-12-19
Branch: main
Status: In progress

## Objective
Cross-check successfully materialized array AST nodes against their originating binary payload records, including recursive array references.

## Work
- [x] Archive this incremental plan before implementation.
- [ ] For each BOS root child, validate the AST node against the corresponding BinaryObject record.
- [ ] Validate BOS object-to-token-kind, Value, and Executable mapping for atoms and arrays.
- [ ] Recursively validate BOS array-reference children against referenced object records; permit empty children only when a cycle closes.
- [ ] Validate each HomogeneousNumberArray child Value equals the corresponding payload element.
- [ ] Update development plan, status, and log.
- [ ] Execute gofmt/tests/fuzz only when an execution environment is available; report actual status.

## Constraints
- Reuse parser/parser_test.go and FuzzParserArbitraryTokenStreams.
- No new test file and no production changes.
- Preserve existing count, order, depth, and generic AST invariants.
