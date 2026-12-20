# Increment 1376 — Mixed ASCII/binary lexical context matrix audit

Date: 2026-12-20
Branch: `main`
Source review: `lexer/lexer.go` at `496d40bd`; `lexer/lexer_test.go` at `c7e9fb31`
CI checkpoint: #3529 / `50592359068` remains queued for source `a58e0b30`.

## Audit findings

Reviewed `Next`, `scanWord`, `scanName`, `scanString`, `skipSpaceAndComments`, and the existing mixed-encoding regression tests.

Existing coverage includes:
- ASCII decimal/name token termination at binary token introducers.
- Literal and immediately evaluated escaped names ending at a binary token.
- Malformed name escapes immediately before a binary token.
- Binary-looking bytes ignored inside comments.
- High byte 0x84 preserved inside a parenthesized string.
- Complete 0xA0–0xFF name-byte range preserved, plus binary token hand-off.
- Byte-classifier tests cover all 256 byte values.

Gap selected for the next source batch:
- The mixed-context test uses one representative introducer (132) inside a parenthesized string and a single binary token sample inside a comment. Expand the context matrix across every introducer byte 128–159, asserting that the complete range remains string/comment data and never starts a binary token inside those contexts.
- Keep the additions in existing `lexer/lexer_test.go`; no new test file.
- Preserve current behavior for token boundaries outside strings/comments; do not change scanner semantics without a PLRM-backed counterexample.

## Incremental plan

| Item | Work | Status |
|---|---|---|
| 1376.1 | Inspect current CI #3529 state and source SHA | [x] Complete |
| 1376.2 | Audit scanner context dispatch and existing regression matrix | [x] Complete |
| 1376.3 | Record precise test-coverage gap and next batch | [x] Complete |
| 1376.4 | Add exhaustive 128–159 string/comment context cases to existing Lexer tests | [ ] Pending — wait until #3529 no longer queued/running |
| 1376.5 | Run gofmt and focused Lexer tests; preserve 100% coverage gate | [ ] Pending |
| 1376.6 | Commit to main and monitor CI/Race/Fuzz/Vet | [ ] Pending |
| 1376.7 | Update syntax matrix and cumulative status with evidence | [ ] Pending |

## CI and branch guardrails

- Do not push source while #3529 is queued/running because workflow concurrency cancels an in-progress run on the same ref.
- Documentation-only commits are safe under current workflow path filters.
- Do not report test success for the source fix until #3529 actually executes and completes.
- Keep Lexer tests consolidated in `lexer/lexer_test.go`.
