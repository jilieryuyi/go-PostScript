# Increment 1145 — Adjacent but non-overlapping []any capacity views

- **Branch:** `main`
- **Status:** planned; implementation and validation pending.
- **Context:** Increment 1144 checks same-start views with different capacities. The region coalescer intentionally merges only ranges whose address intervals overlap. The strict boundary where one capacity range ends exactly where the next begins must remain two independent cloned regions.
- [ ] Add focused coverage to the existing `parser/parser_test.go`; do not create another test file.
- [ ] Create two zero-length `[]any` views over one backing array whose capacity ranges are exactly adjacent (first range ends at the second start).
- [ ] Exercise both Token discovery orders.
- [ ] Assert exact len/cap, distinct cloned element addresses, preserved capacity-tail contents, and caller-storage detachment.
- [ ] Mutate each cloned range and assert no mutation crosses the adjacency boundary or leaks into caller backing.
- [ ] Add a control case with genuinely overlapping ranges to ensure the test distinguishes adjacency from overlap.
- [ ] Update development plan, status, and log incrementally.
- [ ] Run gofmt, focused Parser tests, `go test ./...`, and inspect Go CI / Runner Diagnostic results. Queued or cancelled jobs are not passes.
- **Test organization:** Parser tests remain grouped in `parser/parser_test.go`.
- **Production scope:** no production changes unless a reproducible defect is found.
