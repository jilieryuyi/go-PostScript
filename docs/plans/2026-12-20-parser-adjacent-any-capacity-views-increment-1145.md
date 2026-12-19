# Increment 1145 — Adjacent but non-overlapping []any capacity views

- **Branch:** `main`
- **Status:** regression committed; formatting, execution, and CI verification pending.
- **Context:** Increment 1144 checks same-start views with different capacities. The region coalescer intentionally merges only ranges whose address intervals overlap. The strict boundary where one capacity range ends exactly where the next begins must remain two independent cloned regions.
- [x] Add `TestNewKeepsAdjacentZeroLengthAnyCapacityViewsSeparateAcrossRootOrders` to the existing `parser/parser_test.go`; no new test file.
- [x] Create two zero-length `[]any` views over one backing array whose capacity ranges are exactly adjacent.
- [x] Exercise both Token discovery orders.
- [x] Assert exact len/cap, distinct cloned element addresses, preserved capacity-tail contents, and caller-storage detachment.
- [x] Mutate each cloned range and assert no mutation crosses the adjacency boundary or leaks into caller backing.
- [x] Add a control case with genuinely overlapping ranges to ensure the test distinguishes adjacency from overlap.
- [x] Update development plan, status, and log incrementally.
- [ ] Run gofmt, focused Parser tests, `go test ./...`, and inspect Go CI / Runner Diagnostic results. Execution evidence pending; queued or cancelled jobs are not passes.
- **Test organization:** Parser tests remain grouped in `parser/parser_test.go`.
- **Production scope:** no production changes unless a reproducible defect is found.

- Test commit: `635776241bd72980f326e24ffdc80c510480d7c3`.
