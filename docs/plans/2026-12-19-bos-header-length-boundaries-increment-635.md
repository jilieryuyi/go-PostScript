# Increment 635 — BOS header length and scanner-boundary invariants

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; no CI workflow run found; local Go tests not executed
- Module: `lexer`
- Scope: exercise normal and extended BOS header size boundaries, declared payload length, trailing input preservation, and scanner cursor behavior on truncated input.
- Test placement: append to `lexer/lexer_test.go`; no new test files.
- Production changes: only if the tests demonstrate a concrete decoder defect.
- Acceptance criteria:
  - [x] Covered normal and extended headers for all four BOS encodings.
  - [x] Covered declared size equal to and smaller than both header sizes, plus normal-header truncated payload behavior.
  - [x] Verified trailing whitespace and an integer token remain available after BOS decoding.
  - [x] Verified incomplete normal/extended headers and truncated payload leave the cursor at the expected boundary (introducer-only, completed 3-byte prefix, or payload start).
  - [x] Verified BOS consumes exactly its declared 12-byte extent, leaving the following token to the next scan.
  - [x] CI lookup for test commit `27fad47e3cac9aac43bc2c634f7758f74f44e0d1` returned no workflow runs. Local `gofmt`, `go test ./lexer`, and `go test ./...` were not executed; no passing result is claimed.
