# Unresolved BOS system-name resolver fallback — increment 82 — 2026-12-18

> Branch: `main`
> Baseline: `90ba7a61c44a97937eccc496d9d01b79f86b33dc`
> Scope: verify parser public entry point preserves unresolved BOS system-name references when a resolver declines an index.
> Test organization: extend `parser/parser_test.go`; no new test file.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P82-01 | Audit existing end-to-end resolver tests | Completed | Successful resolution and no-resolver paths exist; explicit resolver-miss path was absent |
| P82-02 | Add one end-to-end BOS fixture with Type 3 and Type 6 names and a resolver returning false | Implemented, pending execution | Both encoded indexes and token kinds survive |
| P82-03 | Verify Type 3 literal/executable attribute and Type 6 immediate-name semantics | Implemented, pending execution | Type 3 stays executable encoded name; Type 6 stays non-executable immediately-evaluated name |
| P82-04 | Keep test in existing parser module test file | Completed | No new test file |
| P82-05 | Run gofmt, focused parser tests, full tests and coverage | Pending | Requires actual Go command output |
| P82-06 | Recheck CI runner after retry | Completed (infrastructure failure confirmed) | Go CI #1596 and Runner Diagnostic #1210 both failed with no steps/logs |
| P82-07 | Archive plan, log, status and coverage evidence | Completed | All records committed on main |

## Implementation record

Added `TestParseSourceWithSystemNameResolverPreservesUnresolvedBOSNames`. The fixture contains a Type 3 executable system name and a Type 6 immediately-evaluated system name. The resolver deliberately returns `("", false)` for every index. Assertions verify that the unresolved `EncodedSystemName.Index` values remain 7 and 8, Type 3 remains `EncodedName` and executable, and Type 6 remains `ImmediatelyEvaluatedName` and non-executable.

No production code changed. The test is appended to the existing `parser/parser_test.go`.

## Verification boundary

The Go CI retry on the prior increment produced another failed Job with no steps/logs. The new test is implemented but not executed; Parser/Lexer coverprofiles remain unavailable and 100.0% statement coverage is not accepted.


## CI evidence — increment 82

- Go CI Run `50283295634` (#1596), Job `155094739207`: completed/failure; Jobs API returned `steps=null`, `logs_url=null`.
- Runner Diagnostic Run `50283295629` (#1210), Job `155094738443`: completed/failure; Jobs API returned `steps=null`, `logs_url=null`.
- No Go command, test output, or coverage artifact is available. The resolver fallback test is implemented but not execution-verified. Parser/Lexer 100.0% statement coverage remains unmeasured and unaccepted.
