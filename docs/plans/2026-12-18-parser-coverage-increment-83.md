# BOS Type 6 encoded-name attribute boundary — increment 83 — 2026-12-18

> Branch: `main`
> Baseline: `8d8bd815214aaa4243a7e6221f2c388638e19178`
> Scope: verify Type 6 immediately-evaluated BOS names ignore the encoded system-name Literal attribute.
> Test organization: extend the existing `TestBinaryObjectNodeExecutableAttributeMatrix` table in `parser/parser_test.go`.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P83-01 | Audit Type 3 / Type 6 encoded-name execution attribute matrix | Completed | Type 3 Literal behavior and Type 6 Executable-bit behavior already covered |
| P83-02 | Add Type 6 EncodedSystemName with Literal=true and no Executable flag | Implemented, pending execution | Result remains ImmediatelyEvaluatedName and non-executable |
| P83-03 | Keep the case in the existing attribute matrix | Completed | No new test function or test file |
| P83-04 | Run gofmt and focused Parser tests | Pending | Actual Go command output required |
| P83-05 | Run full tests and independent Lexer / Parser coverprofiles | Pending | Actual Go command output and coverprofiles required |
| P83-06 | Verify 100.0% Lexer and Parser statement coverage | Pending | Both `go tool cover -func` totals equal 100.0% |
| P83-07 | Archive plan, log, status and coverage evidence | Completed | All records committed on main |

## Implementation record

Extended the existing `TestBinaryObjectNodeExecutableAttributeMatrix` table with a Type 6 record whose `EncodedSystemName.Literal` is true while the outer `BinaryObject.Executable` flag is false. The expected token kind remains `ImmediatelyEvaluatedName` and the node remains non-executable. This distinguishes Type 6 semantics from Type 3 ordinary encoded names, where the encoded Literal bit controls execution.

No production code changes, no new test file, and no standalone test function.

## Verification boundary

The preceding repository CI attempts failed before exposing steps or logs. This increment's test is implemented but not execution-verified until a Go runner produces real output. Lexer / Parser coverprofiles remain unmeasured and 100.0% is not accepted.


## CI evidence — increment 83

- Go CI Run `50283700759` (#1597), Job `155096133639`: completed/failure; Jobs API returned `steps=null`, `logs_url=null`; attempting to fetch job logs returned HTTP 404 BlobNotFound.
- Runner Diagnostic Run `50283700880` (#1211), Job `155096133408`: completed/failure; Jobs API returned `steps=null`, `logs_url=null`.
- No Go command, test output, or coverage artifact was exposed. The new table case is implemented but not execution-verified; Lexer/Parser 100.0% statement coverage remains unmeasured and unaccepted.
