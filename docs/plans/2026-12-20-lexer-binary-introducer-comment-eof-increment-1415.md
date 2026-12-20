# Increment 1415 — Binary-introducer comment-at-EOF matrix

Date: 2026-12-20
Branch: `main`

## Goal
Complete the binary-introducer comment-context matrix with EOF-terminated comments. Increment 1414 covers all 32 bytes with LF, CR, CRLF, and Form Feed followed by a name; this increment verifies that each byte remains inert when the comment runs directly to end-of-file.

## Planned work
- [x] 1415.1 Inspect the existing grouped Lexer matrix and confirm it does not cover comment-at-EOF for every byte.
- [ ] 1415.2 Extend the same test in `lexer/lexer_test.go`; no new test file.
- [ ] 1415.3 Assert a comment containing each byte yields only EOF at the exact source-end offset.
- [ ] 1415.4 Commit the test-only change to `main`.
- [ ] 1415.5 Run gofmt, focused Lexer tests, and `go test ./...` through hosted CI; inspect all remaining checks.
- [ ] 1415.6 Incrementally update plan, development status, and log with actual CI evidence.

## Constraints
- Keep tests grouped in `lexer/lexer_test.go`.
- No production change unless a concrete defect is demonstrated.
- Increment 1414's final CI #3594 (run `50607630955`, job `156156499976`) remains queued with no runner steps/logs. A new push may supersede it; record that accurately and use the newest run for final validation.
- Never infer a test pass from a queued job or missing logs.
