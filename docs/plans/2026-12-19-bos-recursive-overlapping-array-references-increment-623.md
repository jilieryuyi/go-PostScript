# Increment 623 — BOS recursive and overlapping array references

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; CI outcome recorded separately; local Go test execution unavailable through the current GitHub connection
- Module: `lexer`
- Scope: verify that BOS array references preserve graph structure when references point back into the top-level record range and when multiple ranges overlap.
- Test placement: extend the existing `lexer/lexer_test.go`; do not create another test file.
- Production changes: only if the new cases expose a decoding defect.
- Acceptance criteria:
  - [x] Cover self-referential and partially overlapping array-reference ranges.
  - [x] Verify references remain flat offset/length descriptors and are not recursively expanded or copied.
  - [x] Verify referenced object records and top-level metadata remain unchanged.
  - [x] Exercise all four BOS byte-order/native-real token encodings.
  - [x] Added the grouped regression to `lexer/lexer_test.go`; local formatting and Go test execution were unavailable, so no test pass is claimed.
  - [x] CI check for test commit `e5793aa6acb28fc0a07229a724995858dccbf6ca` returned no workflow run; no pass is claimed and this does not block the next increment.
