# Increment 1140 — Zero-length overlapping byte views inside nested BOS cycles

- **Branch:** `main`
- **Status:** plan archived; implementation pending.
- **Prior coverage:** zero-length byte-view overlap is tested across direct Token/BOS roots, and mutual nested BOS cycles are tested through capacity tails. Their interaction inside the same cyclic graph with root-order variation is not yet directly covered.
- [ ] Add a focused test to existing `parser/parser_test.go`; no new test file.
- [ ] Construct two mutually recursive nested BOS nodes and one shared `[]any` bridge, with references stored in nested object-table capacity tails.
- [ ] Place three zero-length byte views with capacities over a common byte backing into distinct nested graph edges: A view [0:0:4], B view [2:2:6], and bridge view [4:4:8].
- [ ] Discover the graph under multiple Token root orders, including bridge-first and BOS-first, and compare each independent Parser snapshot.
- [ ] Assert len/cap retention, transitive overlap identity, byte contents through full-capacity reslices, cycle identity, caller detachment, and snapshot-local mutation propagation only through overlapping regions.
- [ ] Update plan/status/log and inspect CI state.
- **Test organization:** append beside existing nested BOS capacity-tail and overlapping byte-view tests in `parser/parser_test.go`.
- **Production scope:** no production changes unless a regression demonstrates a defect.
- **Validation:** do not mark gofmt or tests passed without execution evidence; CI queue/cancellation is not a pass.
