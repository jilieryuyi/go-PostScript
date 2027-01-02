# Increment 628 — BOS truncation recovery cursor behavior

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; no CI workflow run returned; local Go test execution unavailable through this GitHub connection
- Module: `lexer`
- Scope: lock down lexer cursor behavior after a truncated BOS payload error, without changing the established malformed-record recovery contract.
- Test placement: extend existing `lexer/lexer_test.go`.
- Production changes: only if the current behavior is inconsistent or unsafe.
- Acceptance criteria:
  - [x] Asserted a truncated payload error is reported at the BOS token start.
  - [x] Verified the incomplete payload remains unconsumed after the error.
  - [x] Verified a subsequent `Next` scans the ordinary integer/name sequence at the original payload start with expected offsets and EOF.
  - [x] Covered all four BOS encodings.
  - [x] Local `gofmt`, `go test ./lexer`, and `go test ./...` were not executed; no pass is claimed. CI lookup for test commit `88be7be8881f3ee18a6b786b8b8d04a4526543b7` returned no workflow runs.
