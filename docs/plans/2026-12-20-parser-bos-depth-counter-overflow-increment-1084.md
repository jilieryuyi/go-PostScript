## Increment 1084 — BOS recursive depth counter overflow

- [x] Inspect BOS recursive materialization and existing depth-boundary / extreme-index tests.
- [x] Identify unchecked depth increment when the current depth is the platform maximum int.
- [ ] Add a regression test proving a nested array cannot bypass the configured depth limit through integer overflow.
- [ ] Preserve existing scalar-at-boundary behavior and validate malformed child metadata before reporting depth overflow.
- [ ] Fix recursion with overflow-safe depth propagation; keep tests in parser/parser_test.go.
- [ ] Run focused Parser tests and full go test ./... when a runner is available; report only observed results.
- [ ] Inspect Actions logs and fix concrete failures.
