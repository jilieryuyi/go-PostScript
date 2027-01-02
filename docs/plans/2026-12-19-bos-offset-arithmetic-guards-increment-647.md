# Increment 647 — BOS offset arithmetic and integer-boundary validation

- Date: 2026-12-19
- Branch: `main`
- Status: Implemented; static review complete; CI failed without step details; local Go tests not executed
- Module: `lexer`
- Scope: verify 32-bit on-disk offsets and 16-bit lengths at their extreme values without arithmetic wraparound or invalid slicing.
- Test placement: extend `lexer/lexer_test.go`; no new test file.
- Production changes: only if a regression or missing guard is demonstrated.
- Acceptance criteria:
  - [x] Exercise maximum unsigned 32-bit string/name offsets with non-empty lengths.
  - [x] Exercise maximum positive signed 16-bit name length and maximum unsigned 16-bit string length.
  - [x] Exercise maximum aligned array offset and maximum array length.
  - [x] Cover all four BOS encodings and normal/extended headers through the lexer entry point.
  - [x] Assert deterministic LexError position and cursor boundary; ensure no panic or wrapped acceptance.
  - [x] Preserve valid end-exclusive character-data boundary behavior.
  - [ ] Local gofmt, focused Lexer tests, and full suite were not executed; no pass is claimed.
  - [x] Archive completion in plan, development plan, status, and log.

- Test commit: `2607c946449f1488e78661fcc5d93a1404a4c22e`.
- CI: Runner Diagnostic run `50441115093` failed; job `155637363042` completed with failure and exposed no step details/log URL. No combined status checks were returned. Failure cause is unknown and did not block development.
