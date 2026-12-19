# Increment 1148 — Same-start BOS object-table views with different capacities

- **Branch:** `main`
- **Status:** regression committed; formatting, execution, and CI verification pending.
- **Context:** The recent same-start/different-capacity regression covers `[]any`, while BOS object tables use a separate clone/region path. Verify that zero-length BOS tables sharing a start address but exposing different capacities are cloned as compatible views of one backing region, including cyclic references in capacity-only records.
- [x] Add `TestNewPreservesSameStartZeroLengthBOSTablesWithDifferentCapacitiesAcrossRootOrders` to the existing `parser/parser_test.go`; no new test file.
- [x] Construct two distinct BOS roots whose zero-length `Objects` slices share the same start address but have different capacities.
- [x] Populate capacity-only records with references back to both BOS roots and ordinary payload values.
- [x] Exercise both Token root orders.
- [x] Assert exact table len/cap, same-start cloned backing identity, and preservation of all capacity-tail records.
- [x] Assert capacity-tail BOS references resolve to the cloned roots, not caller objects.
- [x] Mutate cloned capacity-tail records and verify shared-view visibility plus caller-storage isolation.
- [x] Update development plan, status, and log incrementally.
- [ ] Run gofmt, focused Parser tests, `go test ./...`, and inspect Go CI / Runner Diagnostic results. Execution evidence pending; queued or cancelled jobs are not passes.
- **Test organization:** Parser tests remain grouped in `parser/parser_test.go`.
- **Production scope:** no production changes unless a reproducible defect is found.

- Test commit: `ed63837e3fc8b971c993e0b82125572776e69b81`.

- CI snapshot for Increment 1148 test commit `ed63837e3fc8b971c993e0b82125572776e69b81`: Go CI run `50539957577` is pending with no jobs allocated; Runner Diagnostic run `50539957498` is queued with job `155945318898` not started. Combined commit status reports no checks. Increment 1147 Go CI run `50539734636` remains pending with no jobs; its Runner Diagnostic run `50539734728` remains queued (job `155944611309` not started). No gofmt or Go test execution evidence is available; validation remains pending.
