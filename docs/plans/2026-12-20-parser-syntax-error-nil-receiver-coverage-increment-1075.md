# Increment 1075 — Parser SyntaxError nil-receiver coverage

Date: 2026-12-20
Branch: `main`

## Goal
Cover the nil-receiver behavior of `SyntaxError.Error` alongside the recently added `ResolverPanicError` nil-receiver test, keeping all Parser tests consolidated.

## Findings
- Current main head before this increment: `300e48a3b163e35712fcdfb3d20acf8fcaaff072`.
- `SyntaxError.Error` explicitly handles a nil receiver and returns `parser: <nil>`.
- Existing Parser tests exercise non-nil SyntaxError values but do not contain a dedicated nil-receiver assertion.
- Go CI #3173 remains pending without allocated Go jobs; Runner Diagnostic #2787 remains queued. There is no fresh execution result.

## Tasks
- [x] Inspect current main and confirm the nil-receiver branch and absence of a dedicated regression test.
- [x] Archive this incremental plan before code changes.
- [x] Add `TestSyntaxErrorNilReceiver` to existing `parser/parser_test.go`.
- [x] Update the plan, status, and development log.
- [ ] Recheck Actions jobs/logs; execute focused Parser tests when a runner is available.
- [ ] Continue coverage review without claiming unobserved test results.

## Acceptance criteria
- A nil `*SyntaxError` returns exactly `parser: <nil>` without panic.
- No new test file is added.
- CI/coverage status is reported as pending until actual logs/results exist.


## Latest CI observation
- Go CI run 3174 (`50524676594`) for code commit `298271653afc08952c641ffdbb5680665ec50812` is pending and currently has no allocated jobs.
- Runner Diagnostic run 2788 (`50524676595`) is queued; no job logs are available.
- Previous Go CI run 3173 (`50524535020`) was cancelled when the next commit superseded it. Cancellation is not a test result.
