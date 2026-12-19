# Increment 1140 — Zero-length overlapping byte views inside nested BOS cycles

- **Branch:** `main`
- **Status:** regression committed; execution and CI verification pending.
- **Prior coverage:** zero-length byte-view overlap is tested across direct Token/BOS roots, and mutual nested BOS cycles are tested through capacity tails. Their interaction inside the same cyclic graph with root-order variation is not yet directly covered.
- [ ] Add a focused test to existing `parser/parser_test.go`; no new test file.
- [x] Construct two mutually recursive nested BOS nodes and one shared `[]any` bridge, with references stored in nested object-table capacity tails.
- [x] Place three zero-length byte views with capacities over a common byte backing into distinct nested graph edges: A view [0:0:4], B view [2:2:6], and bridge view [4:4:8].
- [x] Discover the graph under multiple Token root orders, including bridge-first and BOS-first, and compare each independent Parser snapshot.
- [x] Assert len/cap retention, transitive overlap identity, byte contents through full-capacity reslices, cycle identity, caller detachment, and snapshot-local mutation propagation only through overlapping regions.
- [x] Update plan/status/log and inspect CI state.
- **Test organization:** append beside existing nested BOS capacity-tail and overlapping byte-view tests in `parser/parser_test.go`.
- **Production scope:** no production changes unless a regression demonstrates a defect.
- **Validation:** do not mark gofmt or tests passed without execution evidence; CI queue/cancellation is not a pass.

- Test commit: `945c0573086f174b99144fe04459286e0e7c1846`; expectation correction: `4468654eeba45c1d6ea8af9e407c63f589dbd0d3`.

- CI snapshot for test-fix commit `4468654eeba45c1d6ea8af9e407c63f589dbd0d3`: Go CI run `50537833981` is pending with no jobs reported; Runner Diagnostic run `50537833954` is queued and job `155938647370` has not started. The earlier Go CI run `50537803857` for the initial test commit was cancelled. No test execution result is available; do not mark formatting or tests passed.
