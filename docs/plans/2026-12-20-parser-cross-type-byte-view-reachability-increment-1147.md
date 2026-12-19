# Increment 1147 — Cross-type reachability of overlapping byte views

- **Branch:** `main`
- **Status:** regression committed; formatting, execution, and CI verification pending.
- **Context:** Recent increments cover byte and `[]any` overlap regions independently. A remaining integration boundary is discovery of overlapping `[]byte` views stored inside the capacity-only tail of a cloned `[]any` graph while some of those byte views are also direct Token roots. Discovery order must not change the resulting alias topology.
- [x] Add `TestNewPreservesOverlappingByteViewsReachableThroughAnyCapacityTailAcrossRootOrders` to the existing `parser/parser_test.go`; no new test file.
- [x] Build a transitive chain of three overlapping `[]byte` views with distinct starts and capacities.
- [x] Store the views in a `[]any` backing array and expose it through a zero-length Token view so capacity-tail traversal is required.
- [x] Expose all byte views as direct Token roots and exercise four root orders.
- [x] Assert cloned `[]any` capacity-tail elements retain the same cloned byte-view identities as direct roots.
- [x] Assert transitive overlap addresses, capacity-tail bytes, and caller-storage detachment.
- [x] Mutate a shared overlap position and verify propagation only inside the cloned graph.
- [x] Update development plan, status, and log incrementally.
- [ ] Run gofmt, focused Parser tests, `go test ./...`, and inspect Go CI / Runner Diagnostic results. Execution evidence pending; queued or cancelled jobs are not passes.
- **Test organization:** Parser tests remain grouped in `parser/parser_test.go`.
- **Production scope:** no production changes unless a reproducible defect is found.

- Test commit: `f46b2fa4e49e6d049a27dbe298b5bdae2e0e04a3`.
