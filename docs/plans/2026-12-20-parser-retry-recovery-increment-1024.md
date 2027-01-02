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
- [x] Add deterministic retry assertions to the existing failure helper.
- [ ] Run gofmt and focused/full tests where execution is available; do not claim unexecuted checks.
- [x] Inspect CI: CI for test commit `f51f6596884b0f02f5a4f05c5b091fe242e3e23c`: Go CI #3090 (`50513231058`) is pending; Runner Diagnostic #2704 (`50513230849`) is queued. Combined status has no entries. Previous Go CI #3089 had zero jobs. No executable test output is available; no pass is claimed.
- [x] Update development plan, status, and this plan.