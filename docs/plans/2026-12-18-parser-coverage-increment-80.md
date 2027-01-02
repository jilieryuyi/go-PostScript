# Parser nested binary payload rollback — increment 80 — 2026-12-18

> Branch: `main`
> Baseline: `5ecf2672ab2673e05628fb6656e62c6a4a4f890e`
> Scope: dictionary parser rollback when nested binary array materialization fails.
> Test organization: extend `parser/parser_test.go` only.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P80-01 | Review parser error propagation from BOS and homogeneous-array materialization into dictionary parsing | Completed (static review) | Child errors propagate to dictionary rollback defer |
| P80-02 | Add malformed BOS child nested in dictionary | Implemented, pending execution | SyntaxError; cursor/depth restored |
| P80-03 | Add malformed homogeneous-array element nested in dictionary | Implemented, pending execution | SyntaxError; cursor/depth restored |
| P80-04 | Keep parser tests consolidated | Completed | No new test file |
| P80-05 | Run gofmt, parser tests, full tests | Pending | Actual Go runner output required |
| P80-06 | Generate parser coverprofile and verify 100.0% | Pending | Actual `go tool cover -func` output required |
| P80-07 | Update status, log and coverage evidence | Completed | Separate increment archived |

## Verification boundary

The existing CI workflow has independent Lexer/Parser coverage collection and a 100% gate. Previous jobs failed without observable steps or logs. This increment will not infer test success or coverage from static review.

## Implementation record

- Extended the existing `TestParseDictionaryFailuresRestoreCursorAndDepth` table with two nested payload failures:
  - BOS object table whose child claims to be an integer but carries a string payload.
  - Homogeneous number array containing a non-numeric element.
- Both cases exercise error propagation from `parseObject` into `parseDictionary` and assert exact restoration of cursor and depth.
- Test commit: `b1d5c9dbcfdd353ea92533e77f074c1fe928dba5`.
- No production code changes and no new test files.
- Execution and coverage remain pending until an actual Go runner provides command output and coverprofiles.

## CI evidence

- Go CI Run `50282506915` (#1593), Job `155092055340`: failure; Jobs API returned `steps=null`, `logs_url=null`.
- Runner Diagnostic Run `50282506879` (#1207), Job `155092054233`: failure; Jobs API returned `steps=null`, `logs_url=null`.
- Neither job exposes a Go command, test output, or coverage artifact. The failure is not evidence that the newly added tests failed.
