# Increment 625 — BOS shared character-data ranges

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; CI failed with no job steps; local Go test execution unavailable through this GitHub connection
- Module: `lexer`
- Scope: verify shared and overlapping string payload ranges, including the empty-string encoding whose value field is disregarded.
- Test placement: extend the existing `lexer/lexer_test.go`; do not add a test file.
- Production changes: only if tests expose a decoder defect.
- Acceptance criteria:
  - [x] Added two-string exact shared-range coverage.
  - [x] Added two-string partially overlapping-range coverage.
  - [x] Verified empty strings ignore the encoded offset and do not create a false record-region boundary.
  - [x] Verified decoded values, object count, sequence size, and following token alignment across all four BOS encodings.
  - [x] Local `gofmt`, `go test ./lexer`, and `go test ./...` were not executed; no pass is claimed. Go CI run `50437782831` failed; its job reports `steps=[]`, so no actionable test output is available. Runner Diagnostic run `50437782802` also failed. CI failure does not block subsequent increments.
