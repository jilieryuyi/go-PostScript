# Increment 620 — BOS object-record validation and scanner recovery

- Date: 2026-12-19
- Branch: main
- Status: Implemented; CI queued, local validation unavailable
- Module: lexer
- Scope: complement existing decoder unit tests with end-to-end scanner assertions for malformed BOS object records, token-start diagnostics, and unconsumed payload recovery.
- Test placement: extend lexer/lexer_test.go; no new test file.
- Production changes: only if end-to-end behavior contradicts existing parser invariants.
- Acceptance criteria:
  - [x] Exercise malformed object type records through Lexer.Next for big/little endian and native-real token variants.
  - [x] Assert errors are *LexError at the BOS introducer and retain binary-object-sequence context.
  - [x] Assert the scanner leaves payload unconsumed on decode failure; subsequent Next calls parse ASCII integer 42, name xxxxx, and EOF.
  - [x] Reused existing direct decoder tests for partial records, character-data offsets/overlap, and array reference alignment/ranges; added only the missing scanner-level recovery coverage.
  - [x] Added test to existing lexer/lexer_test.go; no production changes or extra test files.
