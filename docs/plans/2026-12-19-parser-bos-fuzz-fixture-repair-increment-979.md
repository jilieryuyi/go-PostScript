# Increment 979 — repair remaining Parser BOS graph fuzz fixtures

- [x] Correct the invalid-token fuzz cursor expectation to match Parse preflight's all-or-nothing behavior.
- [x] Generate monotonic, non-overlapping source spans for the two shared BOS token roots, including after token-order permutation.
- [x] Correct the shared-empty/cyclic-sibling AST assertion to account for the intermediate array record before the cycle-closing leaf.
- [x] Correct the shared-cycle-depth fixture's Type 9 length metadata to match its three-record reference payload.
- [ ] Correct the cross-cycle branch fixture's graph assertions to follow the actual record offsets and cycle closure.
- [ ] Correct the mixed shared-DAG and multi-node-cycle assertions to follow the exact materialized graph shape.
- [ ] Keep all Parser regressions in `parser/parser_test.go`; no test-file proliferation.
- [ ] Fix the outstanding gofmt failure and inspect Go CI #2994 race/test results.
- [ ] Re-run Go CI and Runner Diagnostic on the updated main HEAD; mark each verification item only from actual results.

## Evidence

Go CI #2994 on commit `c31689a` reported Lexer and Parser statement coverage at 100.0%, and all three fuzz stages plus Vet passed. The Go formatting gate failed on `parser/parser_test.go`; the full tests and race detector also failed. Current Parser test logs isolate remaining graph-fixture issues in shared BOS roots and cycle-entry parity.

## Verification

Parser coverage gate: passed on #2994. Formatting, full tests, and race: failed. Fuzz and Vet: passed. Detailed fixture repairs and fresh validation pending.


## Code changes

- `212d3c28`: top-level preflight failure now expects cursor 0; shared BOS token roots receive monotonically ordered spans even when the token values are permuted; shared empty/cyclic sibling checks include the intermediate back-edge node; and the shared-cycle depth fixture declares the correct three-record Type 9 payload length.
- Remaining branch/cycle graph cases and gofmt/race diagnostics are still open.
