# Increment 1153 — Repeated BOS token roots under Resolver-time source mutation

- **Branch:** `main`
- **Status:** plan archived; implementation pending.
- **Goal:** Extend the BOS snapshot contract from a single token root to repeated references to one identical caller-owned BOS node. The same payload appears at several Token positions while a separate encoded-name BOS triggers a Resolver callback that mutates the original node header and complete object-table backing.
- [ ] Add one focused test to `parser/parser_test.go`; keep Parser tests consolidated.
- [ ] Construct one nested BOS node with a visible top-level integer and a capacity-only record, plus an outer encoded-name BOS.
- [ ] Place the exact same nested BOS pointer in three Token roots and exercise all distinct positions of the Resolver-triggering token among those roots.
- [ ] In Resolver, mutate all scalar fields of the nested BOS, replace its object-table header, and overwrite visible and capacity-only source records.
- [ ] Assert all three parser token roots point to one shared detached clone, not the caller node; assert original BOS metadata, len/cap, visible value, and capacity-tail value remain intact.
- [ ] Parse and verify all repeated roots materialize the original integer, the Resolver name is resolved exactly once, and cached Parse remains stable.
- [ ] Update plan, status, and log incrementally.
- [ ] Run gofmt, focused Parser test, `go test ./...`, and inspect Go CI / Runner Diagnostic. Pending or cancelled jobs are not passes.
- **No new test file** and no production changes unless the regression exposes a defect.
