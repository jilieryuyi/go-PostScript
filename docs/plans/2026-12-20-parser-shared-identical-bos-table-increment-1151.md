# Increment 1151 — Three BOS roots sharing one identical object-table view

- **Branch:** `main`
- **Status:** regression committed; formatting, execution, and CI verification pending.
- **Context:** Existing coverage exercises overlapping and same-start BOS table views, primarily with different headers. Add the exact-header case where three distinct BOS nodes all reference the same object-table slice (same start, len, and cap). The shared records form a three-node cycle, with one reference stored only in the capacity tail.
- [x] Add `TestNewPreservesOneIdenticalBOSTableSharedByThreeRootsAcrossAllOrders` to the existing `parser/parser_test.go`; no new test file.
- [x] Construct three distinct BOS roots whose `Objects` fields share the exact same backing range and slice header.
- [x] Populate visible and capacity-only records with references that form a cycle through all three roots.
- [x] Exercise all six Token root permutations.
- [x] Assert every cloned BOS remains distinct while all table views preserve identical len/cap and element addresses.
- [x] Assert visible and capacity-tail references point to the corresponding cloned roots.
- [x] Mutate a shared table slot through a clone view and verify visibility through all other views and isolation from caller storage.
- [x] Update development plan, status, and log incrementally.
- [ ] Run gofmt, focused Parser tests, `go test ./...`, and inspect Go CI / Runner Diagnostic results. Execution evidence pending; queued or cancelled jobs are not passes.
- **Test organization:** Parser tests remain grouped in `parser/parser_test.go`.
- **Production scope:** no production changes unless a reproducible defect is found.

- Test commit: `6e02fd2362408a0755582517f4a76d9b7617646f`.

- CI snapshot for Increment 1151 test commit `6e02fd2362408a0755582517f4a76d9b7617646f`: Go CI run `50540528598` is pending with no jobs allocated; Runner Diagnostic run `50540528627` is queued with job `155947132818` not started. Combined commit status reports no checks. Increment 1150 Go CI run `50540372420` has since been cancelled; its Runner Diagnostic run `50540372462` remains queued with job `155946620240` not started. No gofmt or Go test execution evidence is available; validation remains pending.
