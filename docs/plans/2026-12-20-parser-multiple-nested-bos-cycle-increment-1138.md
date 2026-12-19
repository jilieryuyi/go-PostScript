# Increment 1138 — Multiple nested BOS cycles through transitive capacity-tail regions

- **Branch:** `main`
- **Status:** regression committed; execution and CI verification pending.
- **Gap:** Increment 1137 verifies one self-cyclic nested BOS shared through transitive table tails. It does not combine multiple distinct nested BOS roots, a mutual cycle through `[]any`, and shared mutable byte payload identity in the same transitive table graph.
- [ ] Add one focused regression to existing `parser/parser_test.go`; no new test file.
- [x] Build two distinct nested BOS sequences whose object values point to one shared `[]any` container; the container points back to both BOS sequences and to shared bytes.
- [x] Place the two nested sequences in different capacity-tail slots across A/B/C BOS object-table views with A-B/B-C overlap and no direct A-C overlap.
- [x] Discover roots in a deliberately mixed order, with the shared container root preceding BOS table roots.
- [x] Assert both nested BOS identities, mutual cycle edges, container identity, shared byte payload aliasing, table overlap, and caller isolation.
- [x] Update plan/status/log and CI status incrementally.
- [ ] Check formatting, focused Parser test, and full suite only when a runner executes; do not claim unavailable checks.
- **Test organization:** append to `parser/parser_test.go` beside transitive nested BOS capacity-tail tests.
- **Production scope:** no production changes unless a regression demonstrates a defect.
