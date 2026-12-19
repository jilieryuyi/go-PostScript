# Increment 1146 — Adjacent but non-overlapping []byte capacity views

- **Branch:** `main`
- **Status:** regression committed; formatting, execution, and CI verification pending.
- **Context:** Increment 1145 verifies the strict adjacency boundary for `[]any` clone regions. The byte-slice clone path has its own region construction and must preserve the same boundary semantics without merging touching, non-overlapping intervals.
- [x] Add `TestNewKeepsAdjacentZeroLengthByteCapacityViewsSeparateAcrossRootOrders` to the existing `parser/parser_test.go`; no new test file.
- [x] Create two zero-length `[]byte` views over one backing array whose capacity ranges are exactly adjacent.
- [x] Exercise both Token discovery orders.
- [x] Assert exact len/cap, distinct cloned element addresses, preserved capacity-tail bytes, and caller-storage detachment.
- [x] Mutate each cloned range and assert no mutation crosses the adjacency boundary or leaks into caller backing.
- [x] Add a true-overlap control case to prove overlapping byte ranges still share cloned backing.
- [x] Update development plan, status, and log incrementally.
- [ ] Run gofmt, focused Parser tests, `go test ./...`, and inspect Go CI / Runner Diagnostic results. Execution evidence pending; queued or cancelled jobs are not passes.
- **Test organization:** Parser tests remain grouped in `parser/parser_test.go`.
- **Production scope:** no production changes unless a reproducible defect is found.

- Test commit: `ee5aeb99fbe5592d53fbdf2d5477c214230e9434`.

- CI snapshot for Increment 1146 test commit `ee5aeb99fbe5592d53fbdf2d5477c214230e9434`: Go CI run `50539529476` is pending with no jobs allocated; Runner Diagnostic run `50539529609` is queued with job `155943968838` not started. Combined commit status reports no checks. Increment 1145 Go CI run `50539414933` has since been cancelled; its Runner Diagnostic `50539415042` remains queued (job `155943604525` not started). Increment 1144 Go CI `50539241841` is also cancelled and its Runner Diagnostic `50539241784` remains queued. No gofmt or test execution evidence is available; validation is not marked passed.
