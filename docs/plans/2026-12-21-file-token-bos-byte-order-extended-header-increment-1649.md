# Increment 1649 — BOS byte-order variants and extended header

## Goal
Extend file-form `token` integration coverage across all four BOS token types and the eight-byte extended header.

## Scope
- Token types 128–131, covering big/little-endian sequence metadata.
- Verify an integer record decodes consistently to 42 for all four token types.
- Extended header with 256 top-level integer records (count exceeds the normal one-byte header limit).
- Verify array cardinality, final record, success flag, and exact sentinel preservation.
- Keep tests consolidated in vm/vm_test.go.

## Implementation and validation
- [x] Add file-token cases for BOS token types 128, 129, 130, and 131.
- [x] Add an eight-byte extended-header case with 256 top-level records.
- [x] Assert decoded values and the byte following each complete sequence.
- [x] Reuse vm/vm_test.go; no new test file/helper.
- [ ] Run gofmt and targeted VM tests.
- [ ] Run full tests, race, configured fuzz jobs, Vet, and Lexer/Parser 100% coverage gates.
- [ ] Reconcile hosted CI; fix evidenced failures and continue development.

## Progress
Focused BOS byte-order and extended-header VM regressions committed directly to main; hosted validation pending.
