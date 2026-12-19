# Increment 627 — BOS truncated header and payload boundaries

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; no CI workflow run returned; local Go test execution unavailable through this GitHub connection
- Module: `lexer`
- Scope: exercise every truncation boundary in normal and extended BOS headers and payloads.
- Test placement: extend `lexer/lexer_test.go`; do not add another test file.
- Production changes: only when a reproducible panic, incorrect error position, or bounds defect is found.
- Acceptance criteria:
  - [x] Added normal-header truncation cases for each missing-byte boundary.
  - [x] Added extended-header truncation cases for each missing-byte boundary.
  - [x] Added truncated complete-record and character-data payload cases.
  - [x] Asserted BOS errors are `*LexError` at token start with BOS-specific context.
  - [x] Local `gofmt`, `go test ./lexer`, and `go test ./...` were not executed; no pass is claimed. CI lookup for test commit `f8a43b19d28f1a2e198a89bbf47419b7eff1e435` returned no workflow runs.
