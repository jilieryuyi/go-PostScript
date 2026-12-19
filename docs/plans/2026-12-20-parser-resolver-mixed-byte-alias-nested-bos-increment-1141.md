# Increment 1141 — Resolver isolation for mixed byte-view aliases across nested BOS roots

- **Branch:** `main`
- **Status:** plan archived; implementation pending.
- **Context:** Increment 1140 covers zero-length byte views inside nested BOS cycles at Parser construction. This increment adds the missing Resolver-time mutation dimension and mixes zero-length and non-zero-length views.
- [ ] Add one focused regression test to existing `parser/parser_test.go`; do not add a test file.
- [ ] Build a shared byte backing with overlapping views of different lengths, including a zero-length view with non-zero capacity.
- [ ] Reach those views through mutually recursive nested BOS values and a shared `[]any` bridge, while exposing the same nested nodes through separate Token roots.
- [ ] Trigger a system-name Resolver from an earlier outer BOS object; mutate the caller-owned byte backing, nested BOS capacity-tail records, and bridge from inside the callback.
- [ ] Assert all Parser snapshots retain the original alias topology, byte contents, BOS cycle identity, and detached caller storage after Resolver execution.
- [ ] Parse and assert later roots see original snapshot values, Resolver is called once, and the cached Parse result is reused.
- [ ] Update development plan/status/log and inspect CI state.
- **Test organization:** append to `parser/parser_test.go` beside existing Resolver mutation and nested BOS graph tests.
- **Production scope:** no production changes unless the regression exposes a concrete defect.
- **Validation:** record gofmt/test/CI results only when execution evidence exists; queued or cancelled Actions are not passes.
