# Lexer oversized radix-base grammar boundary — increment 41 — 2026-12-18

> Branch: main
> Scope: cover integer-conversion overflow while parsing the radix prefix in both parseNumber and numericSyntax, and verify lexical fallback semantics.
> Test organization: extend lexer/lexer_test.go; no new test files.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P41-01 | Audit existing radix grammar tests | Completed | Normal base bounds, invalid digits, radix value overflow, and separators already covered |
| P41-02 | Cover strconv.Atoi overflow in numericSyntax radix prefix | Completed | Oversized decimal base is not classified as numeric syntax |
| P41-03 | Cover strconv.Atoi overflow in parseNumber radix prefix | Completed | Direct parseNumber call rejects oversized base without panic |
| P41-04 | Verify Next falls back to ordinary Name | Completed | Oversized-base spelling is emitted as a Name, not a numeric-range error |
| P41-05 | Keep tests consolidated | Completed | Reuse lexer/lexer_test.go |
| P41-06 | Run Lexer tests and generate coverprofile | Pending | Requires an allocated Go Actions runner or local execution |
| P41-07 | Archive plan and rolling records | Completed | Increment 41 recorded |

## Rationale

The radix parsing paths convert the base prefix with strconv.Atoi. Existing tests cover legal and out-of-range PostScript bases, but did not exercise a syntactically decimal prefix that itself exceeds the host int range. This increment adds that boundary to both grammar classification and value parsing, and checks the public lexer behavior remains an ordinary name fallback.

## Verification boundary

Test source and documentation are committed and read back from GitHub. Go tests and coverprofile remain pending until an allocated runner or local Go environment executes them. No coverage percentage is claimed.


## Runner outcome

- Go CI #1430 (run 50256546758) failed before runner allocation; Jobs API reports runner_id=0 and steps=[]. No checkout, go test, fuzzing, or coverprofile command ran. P41-06 remains pending; this is an infrastructure failure, not a source test result.
