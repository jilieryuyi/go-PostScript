# Increment 1147 — Cross-type reachability of overlapping byte views

- **Branch:** `main`
- **Status:** planned; implementation and validation pending.
- **Context:** Recent increments cover byte and `[]any` overlap regions independently. A remaining integration boundary is discovery of overlapping `[]byte` views stored inside the capacity-only tail of a cloned `[]any` graph while some of those byte views are also direct Token roots. Discovery order must not change the resulting alias topology.
- [ ] Add focused coverage to the existing `parser/parser_test.go`; do not create another test file.
- [ ] Build a transitive chain of three overlapping `[]byte` views with distinct starts and capacities.
- [ ] Store the views in a `[]any` backing array and expose that array through a zero-length or short-length Token view so capacity-tail traversal is required.
- [ ] Also expose selected byte views as direct Token roots and exercise multiple root orders.
- [ ] Assert cloned `[]any` capacity-tail elements retain the same cloned byte-view identities as direct roots.
- [ ] Assert pairwise overlap addresses, capacity-tail bytes, and caller-storage detachment.
- [ ] Mutate shared overlap positions through different views and verify propagation only inside the cloned graph.
- [ ] Update development plan, status, and log incrementally.
- [ ] Run gofmt, focused Parser tests, `go test ./...`, and inspect Go CI / Runner Diagnostic results. Queued or cancelled jobs are not passes.
- **Test organization:** Parser tests remain grouped in `parser/parser_test.go`.
- **Production scope:** no production changes unless a reproducible defect is found.
