# Increment 1407 — Executable and immediately-evaluated name delimiter matrix

Date: 2026-12-20
Branch: `main`

## Goal
Complete the complementary half of the name delimiter boundary matrix. Increment 1406 covers Literal Name; this increment will systematically exercise all ten ASCII delimiters after executable Name and Immediately Evaluated Name prefixes.

## Planned work
- [ ] 1407.1 Recheck Increment 1406 CI run 50603286286 and inspect all executed steps before deciding whether source changes can proceed without superseding useful validation.
- [ ] 1407.2 Add a table-driven test in `lexer/lexer_test.go` covering the ten ASCII delimiters after a plain executable name (e.g. `left(`) and after an immediately-evaluated name (e.g. `//left(`).
- [ ] 1407.3 Assert token kind, exact name value, raw source Text, start/end byte positions, and that the delimiter remains unconsumed.
- [ ] 1407.4 Reuse one compact table and subtests; do not add another test file or duplicate the Literal Name matrix.
- [ ] 1407.5 Validate through GitHub Actions; inspect and fix any failures. No test pass claim without an executed result.
- [ ] 1407.6 Update plan/status/log and mark only evidenced items complete.

## Constraints
- Work on `main` only.
- Keep all Lexer tests in `lexer/lexer_test.go`.
- Avoid unrelated production-code edits.
- Current CI run 50603286286 targets `3c690212e7ba6dd7f7025a93b768b9a963b3fc16`; latest observed state is pending with its test job queued. Avoid source pushes until the run has meaningfully started or completed, unless a CI failure requires a fix.
