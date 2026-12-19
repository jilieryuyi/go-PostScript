# Increment 661 — Lexer forward-progress and cursor invariants

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; execution pending
- Module: `lexer`
- Scope: add bounded fuzz coverage for forward progress, cursor monotonicity, and stable EOF across arbitrary PostScript and binary-token byte streams.
- Test placement: extend `lexer/lexer_test.go`; do not add another test file.
- Production changes: only if a reproducible no-progress or cursor-invariant defect is exposed.
- Acceptance criteria:
  - [x] Seed empty input, every binary-token introducer byte 128–159, delimiter errors, unterminated constructs, comments, CR/LF/CRLF, and valid ordinary tokens.
  - [x] Bound each fuzz input to 512 bytes.
  - [x] Assert each non-EOF token advances the byte offset.
  - [x] Assert each lexical error advances the byte offset unless the cursor is already at input EOF.
  - [x] Assert offsets never regress and line numbers/columns remain monotonic.
  - [x] Assert EOF is stable across repeated calls and its offset equals input length.
  - [x] Bound calls by input length plus a small constant to detect infinite/no-progress loops.
  - [x] Keep the fuzz target in `lexer/lexer_test.go`.
  - [x] Update this plan, `DEVELOPMENT_PLAN.md`, `DEVELOPMENT_STATUS.md`, and `docs/DEVELOPMENT_LOG.md`.
  - [ ] Record actual formatting, focused/full tests, fuzz, and coverage status accurately.
- CI policy: runner/CI failures do not block independent increments.

- Implementation: `lexer/lexer_test.go`, `FuzzLexerForwardProgressAndCursorInvariants`.
- The target bounds inputs to 512 bytes; checks offset/position monotonicity, forward progress on tokens/errors, bounded EOF reachability, and stable repeated EOF.
- Test commit: `124c2b9a3186ba5c8c2700d8ab5adbe696c47946`.
- Local gofmt, focused/full Go tests, active fuzzing, and coverage have not been executed; no pass is claimed.

- GitHub Actions: Go CI (run 2463) and Runner Diagnostic (run 2077) both concluded failure for test commit `124c2b9a3186ba5c8c2700d8ab5adbe696c47946`. Both job-log downloads returned 404; cause is unconfirmed and no CI pass is claimed.
