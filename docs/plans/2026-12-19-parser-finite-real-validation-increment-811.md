# Increment 811 — reject non-finite real payloads in parser inputs

- Date: 2026-12-19
- Branch: main
- Status: Implemented; runtime validation pending
- Module: parser
- Finding: parser payload validation currently checks that Real values have Go type float64, but does not reject NaN or ±Inf. The same gap exists for binary object type 2 and homogeneous-number-array float elements. These values are not valid PostScript real numbers, and caller-supplied token streams can bypass the lexer.
- Scope: enforce finite real values consistently at all three parser entry paths while preserving valid finite values, including zero and subnormal values.
- Test placement: extend existing `parser/parser_test.go`; no new test file.
- Acceptance criteria:
  - [x] Reject NaN, +Inf, and -Inf in ASCII Real tokens with a positioned SyntaxError.
  - [x] Reject NaN, +Inf, and -Inf in BOS binary real object payloads.
  - [x] Reject NaN, +Inf, and -Inf in homogeneous number arrays.
  - [x] Preserve zero, maximum finite, and positive/negative smallest-subnormal float64 values across ASCII, BOS, and homogeneous-array paths.
  - [x] Updated development plan/status and parser coverage records.
  - [ ] gofmt, focused parser tests, full tests, race, vet, and coverage not executed in this GitHub-only session; no pass claimed.
  - [x] CI checked: Go CI #2653 and Runner Diagnostic #2267 failed; empty step lists and `BlobNotFound` logs.

- CI: Go CI #2653 and Runner Diagnostic #2267 failed. Both jobs returned empty step lists; log downloads returned `BlobNotFound`, so no actionable root cause is available. CI failure does not block development.
