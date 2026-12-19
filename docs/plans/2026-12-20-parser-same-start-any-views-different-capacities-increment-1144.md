# Increment 1144 — Same-start []any views with different capacities

- **Branch:** `main`
- **Status:** planned; implementation and validation pending.
- **Context:** Increment 1142 covers non-empty overlapping `[]any` views; Increment 1143 covers zero-length views at different backing offsets. A separate boundary remains when two views share the exact starting address but have different capacities. The clone-region merge must be independent of tie ordering and preserve the union backing range.
- [ ] Add a focused regression to the existing `parser/parser_test.go`; do not create another test file.
- [ ] Construct same-start views with len zero and different capacities (2 and 6), plus a later zero-length view that overlaps the longer view.
- [ ] Put views in distinct Token roots and exercise root discovery orders with the shorter and longer view encountered first.
- [ ] Assert exact len/cap, union-region identity, overlap element addresses, copied capacity-tail values, and detached caller storage.
- [ ] Mutate the cloned overlap and prove changes propagate only within the cloned shared backing.
- [ ] Include cyclic references in capacity-only `[]any` elements to verify graph identity survives the region merge.
- [ ] Update plan, status, and development log incrementally.
- [ ] Run gofmt, focused Parser test, `go test ./...`, and inspect Go CI / Runner Diagnostic results. Do not report queued jobs as passes.
- **Test organization:** all Parser regressions remain grouped in `parser/parser_test.go`.
- **Production scope:** no production changes unless the regression demonstrates a defect.
