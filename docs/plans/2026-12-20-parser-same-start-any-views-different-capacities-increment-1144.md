# Increment 1144 — Same-start []any views with different capacities

- **Branch:** `main`
- **Status:** regression committed; formatting, execution, and CI verification pending.
- **Context:** Increment 1142 covers non-empty overlapping `[]any` views; Increment 1143 covers zero-length views at different backing offsets. A separate boundary remains when two views share the exact starting address but have different capacities. The clone-region merge must be independent of tie ordering and preserve the union backing range.
- [x] Add `TestNewPreservesSameStartZeroLengthAnyViewsWithDifferentCapacitiesAcrossRootOrders` to the existing `parser/parser_test.go`; no new test file.
- [x] Construct same-start len-zero views with capacities 2 and 6, plus a later zero-length view overlapping the longer view.
- [x] Put views in distinct Token roots and exercise three root discovery orders, including shorter-first and longer-first.
- [x] Assert exact len/cap, union-region identity, overlap element addresses, copied capacity-tail values, and detached caller storage.
- [x] Mutate the cloned overlap and prove changes propagate only within the cloned shared backing.
- [x] Include a self-reference in a capacity-only `[]any` element to verify graph identity survives the region merge.
- [x] Update plan, status, and development log incrementally.
- [ ] Run gofmt, focused Parser test, `go test ./...`, and inspect Go CI / Runner Diagnostic results. Execution evidence is pending; do not report queued jobs as passes.
- **Test organization:** all Parser regressions remain grouped in `parser/parser_test.go`.
- **Production scope:** no production changes unless the regression demonstrates a defect.

- Test commit: `90be26423cdcfe4b444b70c502c8ba081adc9f09`.

- CI snapshot for test commit `90be26423cdcfe4b444b70c502c8ba081adc9f09`: Go CI run `50539241841` is pending with no jobs allocated; Runner Diagnostic run `50539241784` is queued with job `155943054908` not started. Combined status has no checks. Previous increment 1143 Go CI run `50539034351` is now `cancelled`; its Runner Diagnostic run `50539034314` remains queued. No gofmt/test execution evidence is available; both increments remain unverified.
