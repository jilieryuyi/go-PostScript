# Increment 627 — BOS truncated header and payload boundaries

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; CI Go run failed before exposing steps; local Go test execution unavailable through this GitHub connection
- Module: `lexer`
- Scope: exercise every truncation boundary in normal and extended BOS headers and payloads.
- Test placement: extend `lexer/lexer_test.go`; do not add another test file.
- Production changes: only when a reproducible panic, incorrect error position, or bounds defect is found.
- Acceptance criteria:
  - [x] Added normal-header truncation cases for each missing-byte boundary.
  - [x] Added extended-header truncation cases for each missing-byte boundary.
  - [x] Added truncated complete-record and character-data payload cases.
  - [x] Asserted BOS errors are `*LexError` at token start with BOS-specific context.
  - [x] Local `gofmt`, `go test ./lexer`, and `go test ./...` were not executed; no pass is claimed. CI Go run `50437990112` and Runner Diagnostic run `50437990111` failed; Go job reports `steps=[]`, so no test output or root cause is available. CI failure does not block further increments.
