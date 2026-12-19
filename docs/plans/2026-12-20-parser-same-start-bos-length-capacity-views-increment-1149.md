# Increment 1149 — Same-start BOS object-table views with different lengths and capacities

- **Branch:** `main`
- **Status:** planned; implementation and validation pending.
- **Context:** Increment 1148 covers same-start zero-length BOS object-table views. Add the complementary non-empty view case to ensure ordinary visible elements and capacity-only elements remain coherent when the same backing region is represented by different slice headers.
- [ ] Add focused coverage to the existing `parser/parser_test.go`; do not create another test file.
- [ ] Construct two BOS roots whose object-table slices share a start address but have different lengths and capacities.
- [ ] Put cyclic BOS references in visible and capacity-only slots.
- [ ] Exercise both Token root orders.
- [ ] Assert exact len/cap and shared cloned addresses for every common visible/capacity slot.
- [ ] Assert capacity-only records remain reachable only through the wider view and target cloned BOS roots.
- [ ] Mutate shared and capacity-only cloned slots; verify visibility and caller-storage isolation.
- [ ] Update development plan, status, and log incrementally.
- [ ] Run gofmt, focused Parser tests, `go test ./...`, and inspect Go CI / Runner Diagnostic results. Queued or cancelled jobs are not passes.
- **Test organization:** Parser tests remain grouped in `parser/parser_test.go`.
- **Production scope:** no production changes unless a reproducible defect is found.
