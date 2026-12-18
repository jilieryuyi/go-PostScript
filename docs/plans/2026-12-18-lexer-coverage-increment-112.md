# Nil system-name resolver function behavior — increment 112 — 2026-12-18

Branch: main
Baseline: 4cfe096ce3e99c836f0e782baa3d9ee89fd4e9e0
Scope: Close a small, explicit Lexer API edge case in SystemNameResolverFunc; keep the test in lexer/lexer_test.go.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| L112-01 | Inspect resolver adapter and existing Lexer resolver tests | Completed | Confirm nil function adapter has a dedicated defensive branch |
| L112-02 | Add nil-adapter test to existing Lexer test file | Completed | Calling ResolveSystemName on a nil SystemNameResolverFunc returns empty name and false |
| L112-03 | Keep test organization module-local | Completed | No new test file; test remains in lexer/lexer_test.go |
| L112-04 | Run gofmt, focused Lexer test and full Go suite | Pending | Mark complete only with actual Go command output |
| L112-05 | Measure independent Lexer/Parser statement coverage | Pending | Record actual percentages; 100.0% remains unaccepted until measured |

## Rationale

The adapter method explicitly checks a nil function receiver before invoking it. This is a public defensive behavior and deserves a direct regression test. The test is intentionally small and stays with the existing Lexer tests rather than creating another file.

## Verification boundary

No Go execution environment or usable CI test log has yet been demonstrated for the current work. Do not claim formatting, tests, or coverage passed without command output. CI Runner failures must not block the next planned increment.
