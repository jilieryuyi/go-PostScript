# Increment 1149 — Same-start BOS object-table views with different lengths and capacities

- **Branch:** `main`
- **Status:** regression committed; formatting, execution, and CI verification pending.
- **Context:** Increment 1148 covers same-start zero-length BOS object-table views. Add the complementary non-empty view case to ensure ordinary visible elements and capacity-only elements remain coherent when the same backing region is represented by different slice headers.
- [x] Add `TestNewPreservesSameStartNonEmptyBOSTablesWithDifferentLengthsAndCapacitiesAcrossRootOrders` to the existing `parser/parser_test.go`; no new test file.
- [x] Construct two BOS roots whose object-table slices share a start address but have different lengths and capacities (1/2 and 3/5).
- [x] Put cyclic BOS references in visible and capacity-only slots.
- [x] Exercise both Token root orders.
- [x] Assert exact len/cap and shared cloned addresses for every common capacity slot.
- [x] Assert capacity-only records remain reachable only through the wider view and target cloned BOS roots.
- [x] Mutate shared and capacity-only cloned slots; verify visibility and caller-storage isolation.
- [x] Update development plan, status, and log incrementally.
- [ ] Run gofmt, focused Parser tests, `go test ./...`, and inspect Go CI / Runner Diagnostic results. Execution evidence pending; queued or cancelled jobs are not passes.
- **Test organization:** Parser tests remain grouped in `parser/parser_test.go`.
- **Production scope:** no production changes unless a reproducible defect is found.

- Test commit: `4d023e4c02f0663c756440716febf0b499c8585e`.

- CI snapshot for Increment 1149 test commit `4d023e4c02f0663c756440716febf0b499c8585e`: Go CI run `50540102541` is pending with no jobs allocated; Runner Diagnostic run `50540102515` is queued with job `155945765688` not started. Combined commit status reports no checks. Increment 1148 Go CI run `50539957577` has since been cancelled; its Runner Diagnostic run `50539957498` remains queued with job `155945318898` not started. No gofmt or Go test execution evidence is available; validation remains pending.
