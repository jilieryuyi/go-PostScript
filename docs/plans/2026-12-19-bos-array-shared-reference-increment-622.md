# Increment 622 — BOS shared array-reference boundaries

- Date: 2026-12-19
- Branch: main
- Status: Implemented; CI failed without available job diagnostics; local validation unavailable
- Module: lexer
- Scope: verify multiple array records can reference the same final object-record range without misalignment or overrun.
- Test placement: extend lexer/lexer_test.go; no new test file.
- Production changes: only if tests expose a defect.
- Acceptance criteria:
  - [x] Two top-level array references share the same subsidiary range.
  - [x] The shared range ends exactly at the object-record boundary.
  - [x] Cover all four BOS encodings.
  - [x] Verify offsets, lengths, subsidiary values, and following name-token alignment.
  - [x] CI runs failed without job steps/logs; local gofmt/tests were not executed and no pass is claimed.
