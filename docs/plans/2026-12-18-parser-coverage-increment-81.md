# BOS object metadata validation — increment 81 — 2026-12-18

> Branch: `main`
> Baseline: `7df6109dc19f58d666ed29f629b88e915079490f`
> Scope: close a missing BOS Type 6 encoded-system-name metadata case without creating another parser test function.
> Test organization: extend the existing metadata table in `parser/parser_test.go`.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P81-01 | Audit existing BOS object metadata validation coverage | Completed (static review) | Found existing consolidated `TestBinaryObjectNodeRejectsInvalidLengthMetadata` |
| P81-02 | Add Type 6 encoded-system-name sentinel rejection case to the existing table | Completed (implemented) | Invalid non-sentinel length returns the expected SyntaxError |
| P81-03 | Remove redundant standalone test and keep cases consolidated | Completed | No duplicate test function and no new test file |
| P81-04 | Run gofmt and focused parser tests | Pending | Actual Go command output required |
| P81-05 | Run full tests and generate Parser/Lexer coverprofiles | Pending | Actual Go command output and coverprofile required |
| P81-06 | Verify 100.0% Parser and Lexer statement coverage | Pending | `go tool cover -func` reports 100.0% for each package |
| P81-07 | Archive plan, log, status and coverage evidence | Completed | This increment is recorded in all four documents |

## Implementation record

- Initial audit identified that nearly all proposed malformed metadata cases already existed in the consolidated parser table. A temporary duplicate standalone test was removed rather than retained.
- The only missing case identified was Type 6 (`ImmediatelyEvaluatedName`) carrying an `EncodedSystemName` payload without the required `0xffff` sentinel. Added this case to the existing `TestBinaryObjectNodeRejectsInvalidLengthMetadata` table.
- No production code changes and no new test file or standalone test function.
- Test consolidation commit: `262858b2cb23561f3c5fd7ba193e088943f50ca4`.

## Verification boundary

No Go command output or coverprofile has been obtained. The test change is implemented but execution remains pending. CI infrastructure failures are not classified as source failures or test success.


## CI evidence — increment 81

- Go CI Run `50282911947` (#1595), Job `155093450110`: completed/failure; Jobs API returned `steps=null`, `logs_url=null`.
- Runner Diagnostic Run `50282911772` (#1209), Job `155093449410`: completed/failure; Jobs API returned `steps=null`, `logs_url=null`.
- Neither job exposes a Go command, test output, or coverage artifact. This is an infrastructure/runner-startup failure, not evidence that the source tests failed or passed.
- Focused Parser tests, full tests, Race/Fuzz/Vet, and Parser/Lexer coverprofiles remain pending. 100.0% statement coverage remains unmeasured and unaccepted.
