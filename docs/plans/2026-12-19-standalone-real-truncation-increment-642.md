# Increment 642 — standalone binary Real truncation and cursor boundaries

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; CI failed without accessible diagnostics; local runtime tests not executed
- Module: `lexer`
- Scope: lock down truncated four-byte payload behavior for standalone binary Real token codes 138, 139, and 140.
- Test placement: extend `lexer/lexer_test.go`; no new test file.
- Production changes: only if tests expose a concrete defect.
- Acceptance criteria:
  - [x] Cover payload lengths 0, 1, 2, and 3 for each token code.
  - [x] Assert the exact truncation error and its source position.
  - [x] Assert the lexer cursor remains immediately after the introducer; incomplete payload bytes are not partially consumed.
  - [x] Retain the complete-payload and following-token boundary assertions from Increment 641.
  - [ ] Run gofmt, focused Lexer tests, and full suite when a Go runner is available; report unexecuted checks honestly.
  - [x] Archive implementation and current CI evidence in plan, development plan, status, and log.

- Test commit: `13d7a78883ee3d8117c1b71157f65511ad473693`.
- CI runs `50440257706` (Go CI) and `50440257701` (Runner Diagnostic) completed with failure; both jobs exposed no step summaries, and job-log retrieval returned 404 BlobNotFound, so the failure cause is undetermined.
- Local gofmt and Go tests were not executed.
