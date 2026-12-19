# Increment 984 — Homogeneous-array payload preflight

- [ ] Add a non-mutating validator for the HomogeneousNumberArray payload representation: only `[]any` containing int64 or finite float64 values; nil and non-slice payloads remain invalid, empty slices remain valid.
- [ ] Invoke homogeneous-array validation during complete token-stream preflight, before any ordinary or BOS EncodedName resolver callback can run.
- [ ] Preserve the existing SyntaxError messages and token Start position for malformed payloads.
- [ ] Extend the existing resolver-preflight test in `parser/parser_test.go`; do not create another test file or split the module test grouping.
- [ ] Review depth-boundary implications separately: this increment validates payload shape only and must not change composite depth accounting.
- [ ] Inspect CI #3016 / Runner Diagnostic #2630; obtain real output if available. CI queue delays do not block code progress.
- [ ] Update plan, DEVELOPMENT_STATUS, and DEVELOPMENT_LOG with actual code/test/CI evidence.

## Baseline

- Branch: `main`.
- Starting HEAD: `184e20e97a90fcd57abb456624b7f69fb7f8efa8` (increment 983 CI plan archive).
- `validateTokenStreamSourceOrder` validates token kind, spans, coordinates, structural payloads, and ordinary atom payloads before parsing.
- `HomogeneousNumberArray` is currently validated only in `parseObject`, after any earlier EncodedName token could already invoke the caller-provided resolver.
- Existing `TestParseHomogeneousNumberArrayRejectsMalformedPayloads` defines the expected error contract; keep that behavior unchanged.
- No local Go execution is available in this workflow; do not claim tests or formatting passed without runner output.
