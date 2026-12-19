# Increment 620 — BOS object-record validation and scanner recovery

- Date: 2026-12-19
- Branch: main
- Status: Planned
- Module: lexer
- Scope: complement existing decoder unit tests with end-to-end scanner assertions for malformed BOS object records, token-start diagnostics, and unconsumed payload recovery.
- Test placement: extend lexer/lexer_test.go; no new test file.
- Production changes: only if end-to-end behavior contradicts existing parser invariants.
- Acceptance criteria:
  - [ ] Exercise malformed object type/tag records through Lexer.Next in big/little endian and native-real token variants.
  - [ ] Assert errors are LexError at the BOS introducer and retain binary-object-sequence context.
  - [ ] Assert the scanner leaves payload unconsumed on decode failure and subsequent Next calls parse remaining ASCII input deterministically.
  - [ ] Reconfirm existing direct decoder coverage for partial record, character-data overlap/out-of-bounds, and array reference alignment/ranges without duplicating tests.
  - [ ] Record local validation and CI status accurately.
