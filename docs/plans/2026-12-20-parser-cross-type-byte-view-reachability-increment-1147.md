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

- CI snapshot for Increment 1147 test commit `f46b2fa4e49e6d049a27dbe298b5bdae2e0e04a3`: Go CI run `50539734636` is pending with no jobs allocated; Runner Diagnostic run `50539734728` is queued with job `155944611309` not started. Combined commit status reports no checks. Increment 1146 Go CI run `50539529476` has since been cancelled; its Runner Diagnostic run `50539529609` remains queued (job `155943968838` not started). No gofmt or Go test execution evidence is available; validation remains pending.
