# Increment 1139 — Resolver isolation across mutually recursive nested BOS capacity tails

- **Branch:** `main`
- **Status:** regression committed; execution and CI verification pending.
- **Prior coverage:** Increment 1138 combines two nested BOS nodes with a shared `[]any` cycle and transitive capacity-tail table views, but it only validates construction-time snapshot cloning. Existing resolver-mutation tests cover simpler nested graphs.
- [ ] Add a regression in existing `parser/parser_test.go`, adjacent to the transitive nested BOS resolver/snapshot tests.
- [x] Construct two nested BOS nodes with mutual references through their object-table capacity tails and a shared `[]any` bridge that points to both nodes.
- [x] Make the graph reachable from distinct slots in a three-view A-B-C transitive object-table overlap; ensure A and C do not directly overlap.
- [x] Trigger exactly one resolver callback from the first visible record while the nested nodes and graph edges remain hidden in capacity tails / zero-visible nested tables.
- [x] In the callback mutate caller-owned outer table records, nested BOS object tables, and shared container entries.
- [x] Parse the snapshot and assert resolver result, later roots, mutually recursive identity, table overlap, unchanged snapshot values, one resolver call, and cached Parse behavior.
- [x] Update plan/status/log and record CI state.
- **Test organization:** only append to `parser/parser_test.go`; no new test file.
- **Production scope:** no production changes unless the regression exposes a defect.
- **Validation:** record only checks actually executed by CI; queue/cancellation is not a passing test result.

- CI snapshot for test commit `d7e8c09c2c6ef73782ac1454467db190278c40cc`: Go CI run `50537538247` is pending with no jobs reported; Runner Diagnostic run `50537538291` is queued, job `155937717773` remains queued and has not started. Prior Go CI run `50537247187` for the previous increment was cancelled. No test execution result is available; formatting and tests remain unverified.
