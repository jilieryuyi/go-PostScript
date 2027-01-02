# Increment 1150 — Cross-linked zero-length BOS and []any capacity-tail views

- **Branch:** `main`
- **Status:** regression committed; formatting, execution, and CI verification pending.
- **Context:** Increments 1148–1149 verify same-start BOS object-table views independently. This increment composes that graph with zero-length, overlapping `[]any` views stored inside BOS capacity-only records; the `[]any` capacity tails point back to multiple BOS roots. This checks cross-type identity reconstruction rather than either slice family in isolation.
- [x] Add `TestNewPreservesCrossLinkedZeroLengthBOSAndAnyCapacityViewsAcrossRootOrders` to the existing `parser/parser_test.go`; no new test file.
- [x] Create two BOS roots with zero-length object-table views sharing a start address but having different capacities (2 and 3).
- [x] Store two zero-length, overlapping `[]any` views in capacity-only BOS object records (capacities 3 and 2).
- [x] Put references to both BOS roots in the `[]any` capacity tails, forming a cross-type cyclic graph.
- [x] Exercise both BOS Token root orders.
- [x] Assert BOS and `[]any` len/cap headers, relative backing offsets, shared cloned storage, and cloned-root identity.
- [x] Mutate overlapping cloned `[]any` and BOS capacity-tail slots; verify alias visibility and caller-storage isolation.
- [x] Update development plan, status, and log incrementally.
- [ ] Run gofmt, focused Parser tests, `go test ./...`, and inspect Go CI / Runner Diagnostic results. Execution evidence pending; queued or cancelled jobs are not passes.
- **Test organization:** Parser tests remain grouped in `parser/parser_test.go`.
- **Production scope:** no production changes unless a reproducible defect is found.

- Test commit: `72c8486187bcfb2f553dbe0155056ee43deb9b6f`.

- CI snapshot for Increment 1150 test commit `72c8486187bcfb2f553dbe0155056ee43deb9b6f`: Go CI run `50540372420` is pending with no jobs allocated; Runner Diagnostic run `50540372462` is queued with job `155946620240` not started. Combined commit status reports no checks. Increment 1149 Go CI run `50540102541` has since been cancelled; its Runner Diagnostic run `50540102515` remains queued with job `155945765688` not started. No gofmt or Go test execution evidence is available; validation remains pending.
