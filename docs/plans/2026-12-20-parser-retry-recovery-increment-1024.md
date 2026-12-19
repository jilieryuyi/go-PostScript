# Increment 1024 — Retry stability before caller-directed recovery

Date: 2026-12-20
Branch: `main`
Base: `3a3fbd7caddfdadd418e33302f4fd249c2165582`

## Goal
Verify that repeated low-level parseObject attempts on the same malformed composite remain deterministic before the caller explicitly skips its token range and resumes parsing.

## Scope
- Extend the existing `TestRepeatedCompositeFailuresDoNotContaminateLaterParsing` in `parser/parser_test.go`.
- After each failure, retry at the same cursor and assert the same diagnostic, zero depth, and unchanged current token.
- Only after the retry, perform the existing caller-directed skip and verify the next valid composite parses.
- Keep tests grouped; no new test file and no production change unless a defect is exposed.

## Checklist
- [x] Inspect main, existing recovery tests, and Parser rollback implementation.
- [x] Archive this incremental plan before implementation.
- [ ] Add deterministic retry assertions to the existing failure helper.
- [ ] Run gofmt and focused/full tests where execution is available; do not claim unexecuted checks.
- [ ] Inspect CI for the test commit and record exact workflow/job state.
- [ ] Update development plan, status, and this plan.