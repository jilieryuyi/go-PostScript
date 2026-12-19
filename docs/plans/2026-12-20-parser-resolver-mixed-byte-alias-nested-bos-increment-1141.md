# Increment 1141 — Resolver isolation for mixed byte-view aliases across nested BOS roots

- **Branch:** `main`
- **Status:** regression committed; execution and CI verification pending.
- **Context:** Increment 1140 covers zero-length byte views inside nested BOS cycles at Parser construction. This increment adds the missing Resolver-time mutation dimension and mixes zero-length and non-zero-length views.
- [ ] Add one focused regression test to existing `parser/parser_test.go`; do not add a test file.
- [x] Build a shared byte backing with overlapping views of different lengths, including a zero-length view with non-zero capacity.
- [x] Reach those views through mutually recursive nested BOS values and a shared `[]any` bridge, while exposing the same nested nodes through separate Token roots.
- [x] Trigger a system-name Resolver from an earlier outer BOS object; mutate the caller-owned byte backing, nested BOS capacity-tail records, and bridge from inside the callback.
- [x] Assert all Parser snapshots retain the original alias topology, byte contents, BOS cycle identity, and detached caller storage after Resolver execution.
- [x] Parse and assert later roots see original snapshot values, Resolver is called once, and the cached Parse result is reused.
- [x] Update development plan/status/log and inspect CI state.
- **Test organization:** append to `parser/parser_test.go` beside existing Resolver mutation and nested BOS graph tests.
- **Production scope:** no production changes unless the regression exposes a concrete defect.
- **Validation:** record gofmt/test/CI results only when execution evidence exists; queued or cancelled Actions are not passes.

- Test commit: `a231dc961dfa7fdd4a68dee3b3495e2865b872cd`; AST assertion correction: `00cd3ebe5a9603d6fed229685900cf05dbf6436b`; caller graph assertion correction: `d6fe520ed98df3dc9c21f44283a157a9eec88321`.

- CI snapshot for Increment 1141 test-fix commit `d6fe520ed98df3dc9c21f44283a157a9eec88321`: Go CI run `50538250512` remains pending with no jobs reported; Runner Diagnostic run `50538250452` is queued, job `155939946166` has not started. The previous Go CI run `50538215223` for the AST assertion commit was cancelled. No test execution result is available; gofmt and tests are not marked passed.
