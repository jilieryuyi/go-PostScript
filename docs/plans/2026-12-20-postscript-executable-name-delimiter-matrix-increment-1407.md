# Increment 1407 — Executable and immediately-evaluated name delimiter matrix

Date: 2026-12-20
Branch: `main`

## Goal
Complete the complementary half of the name delimiter boundary matrix. Increment 1406 covers Literal Name; this increment will systematically exercise all ten ASCII delimiters after executable Name and Immediately Evaluated Name prefixes.

## Planned work
- [x] 1407.1 Recheck Increment 1406 CI run 50603286286; it remained queued with no steps, so proceeded with the planned test-only change rather than leaving development stalled.
- [x] 1407.2 Add a table-driven test in `lexer/lexer_test.go` covering the ten ASCII delimiters after a plain executable name (e.g. `left(`) and after an immediately-evaluated name (e.g. `//left(`).
- [x] 1407.3 Assert token kind, exact name value, raw source Text, start/end byte positions, and that the delimiter remains unconsumed.
- [x] 1407.4 Reuse one compact table and subtests; do not add another test file or duplicate the Literal Name matrix.
- [ ] 1407.5 Validate through GitHub Actions; inspect and fix any failures. No test pass claim without an executed result. Run `50603482976` targeting source SHA `9b4774a5b2d3aa5a39c851982d9b0c4db4c5a487` remained queued and was cancelled by Increment 1408 source push. Replacement run `50603764319` includes the 1406–1408 lexer tests and is currently queued; no test result is yet available.
- [x] 1407.6 Update plan/status/log and mark only evidenced items complete.

## Constraints
- Work on `main` only.
- Keep all Lexer tests in `lexer/lexer_test.go`.
- Avoid unrelated production-code edits.
- CI run 50603286286 targeting `3c690212e7ba6dd7f7025a93b768b9a963b3fc16` remained pending/queued with no executed steps and was cancelled by the next source push. Replacement run 50603482976 targets `9b4774a5b2d3aa5a39c851982d9b0c4db4c5a487`, which includes both the Increment 1406 literal-name matrix and this Increment 1407 executable-name matrix; latest observed state pending/queued. No tests are reported as passed.
