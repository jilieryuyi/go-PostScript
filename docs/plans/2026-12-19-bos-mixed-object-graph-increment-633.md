# Increment 633 — BOS mixed object graph and data-region integration

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; no CI workflow run found; local Go tests not executed
- Module: `lexer`
- Scope: combine array references, Name/String payload references, and unreachable object records in the same BOS payload; verify record-count and data-boundary consistency.
- Test placement: append to `lexer/lexer_test.go`; keep same-module tests together.
- Production changes: only for a demonstrated decoding defect.
- Acceptance criteria:
  - [x] Decoded nested array references whose target records include Name/String values.
  - [x] Decoded String and Name objects sharing one character-data region.
  - [x] Verified unreachable subsidiary records are retained when valid and rejected when their type is invalid.
  - [x] Verified top-level object count cannot extend into character-data bytes; array-reference crossing remains covered by Increment 630.
  - [x] CI lookup for test commit `06664ed2e9751c1f355e2c3841fa43d6c59b2088` returned no workflow runs. Local `gofmt`, `go test ./lexer`, and `go test ./...` were not executed; no passing result is claimed.
