# Increment 1143 — Zero-length overlapping []any views across nested BOS roots

- **Branch:** `main`
- **Status:** planned; implementation and validation pending.
- **Context:** Increment 1140 covers zero-length overlapping byte views, while Increment 1142 covers non-empty overlapping `[]any` views. The zero-length `[]any` case exercises a distinct slice-cloning path and should verify that capacity-backed references remain discoverable and preserve transitive aliasing.
- [ ] Add one focused regression to the existing `parser/parser_test.go`; do not create a new test file.
- [ ] Build three zero-length `[]any` views with equal non-zero capacity over offsets 0, 2, and 4; the middle view must bridge the first and last ranges.
- [ ] Store the views in nested BOS object-table capacity tails and include cyclic references to the BOS roots.
- [ ] Exercise multiple Token root discovery orders.
- [ ] Assert len/cap, transitive overlap identity, cloned graph references, caller-storage detachment, and Resolver mutation isolation.
- [ ] Verify Resolver invocation count and cached Parse result.
- [ ] Update the development plan, status, and log incrementally after implementation.
- [ ] Run gofmt, focused Parser tests, `go test ./...`, and inspect current-HEAD Go CI / Runner Diagnostic output.
- **Test organization:** keep all Parser cases in `parser/parser_test.go`.
- **Production scope:** no production changes unless a reproducible defect is found.
- **Validation rule:** queued/cancelled Actions are not passes; record only execution evidence.
