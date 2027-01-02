# Increment 1421 — Multiline lexical-error recovery boundaries

Date: 2026-12-20
Branch: `main`

## Goal
Extend the existing deterministic post-error recovery matrix to cover malformed hexadecimal and ASCII85 strings after CRLF prefixes. Verify that recovery consumes the malformed token through its documented boundary and that the next token and EOF positions remain exact.

## Plan
- [x] 1421.1 Recheck latest main and CI #3599.
- [x] 1421.2 Inspect existing deterministic error-recovery and stable-EOF tests.
- [x] 1421.3 Add CRLF-prefixed malformed hex and ASCII85 cases to the existing recovery table in `lexer/lexer_test.go`.
- [x] 1421.4 Assert exact next-token start/end and stable repeated EOF positions.
- [ ] 1421.5 Update plan/status/log and inspect the latest CI.

## Acceptance
- Error is a `*LexError` with the expected message prefix.
- The next valid token after the malformed string is returned at the expected byte offset, line, and column.
- EOF is returned consistently on repeated calls at the exact source end.
- No additional test file; no production code change unless a demonstrated defect requires it.

## Validation
gofmt, focused/full tests, coverage, Race, Fuzz, Vet, and hosted CI remain pending until executed. Queued CI is not a pass.
