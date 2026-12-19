# Increment 1148 — Same-start BOS object-table views with different capacities

- **Branch:** `main`
- **Status:** planned; implementation and validation pending.
- **Context:** The recent same-start/different-capacity regression covers `[]any`, while BOS object tables use a separate clone/region path. Verify that zero-length BOS tables sharing a start address but exposing different capacities are cloned as compatible views of one backing region, including cyclic references in capacity-only records.
- [ ] Add focused coverage to the existing `parser/parser_test.go`; do not create another test file.
- [ ] Construct two distinct BOS roots whose zero-length `Objects` slices share the same start address but have different capacities.
- [ ] Populate capacity-only records with references back to both BOS roots and ordinary payload values.
- [ ] Exercise both Token root orders.
- [ ] Assert exact table len/cap, same-start cloned backing identity, and preservation of all capacity-tail records.
- [ ] Assert capacity-tail BOS references resolve to the cloned roots, not caller objects.
- [ ] Mutate cloned capacity-tail records and verify shared-view visibility plus caller-storage isolation.
- [ ] Update development plan, status, and log incrementally.
- [ ] Run gofmt, focused Parser tests, `go test ./...`, and inspect Go CI / Runner Diagnostic results. Queued or cancelled jobs are not passes.
- **Test organization:** Parser tests remain grouped in `parser/parser_test.go`.
- **Production scope:** no production changes unless a reproducible defect is found.
