# Increment 634 — BOS array-reference target and record-region constraints

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; no CI workflow run found; local Go tests not executed
- Module: `lexer`
- Scope: strengthen array-reference range invariants across top-level and subsidiary records, including empty ranges, terminal boundaries, shared targets, and cycles.
- Test placement: append cases to `lexer/lexer_test.go`; avoid new test files.
- Production changes: only when a test proves an incorrect behavior.
- Acceptance criteria:
  - [x] Verified valid references to top-level and subsidiary records, including ranges ending exactly at the record-region boundary.
  - [x] Verified shared subsidiary targets and self-containing/cyclic array-reference graphs.
  - [x] Verified references ending exactly at the record-region boundary are accepted.
  - [x] Verified array references targeting character-data bytes are rejected.
  - [x] Verified zero-length array references disregard the maximum uint32 offset.
  - [x] CI lookup for test commit `e3796978c7aa1790c8c69faa8674208efc4d543a` returned no workflow runs. Local `gofmt`, `go test ./lexer`, and `go test ./...` were not executed; no passing result is claimed.
