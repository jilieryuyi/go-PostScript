# ParseSource lexical error contract — increment 114 — 2026-12-18

Branch: main
Baseline: ba237dc26d1fefc24905b498dadac7eca91f28e5

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P114-01 | Inspect ParseSource lexical-error path and existing end-to-end test | Completed | Existing test checks only error type; scanString reports the opening delimiter position and stable message |
| P114-02 | Strengthen existing lexical-error subtest | Completed | Assert non-nil error, *lexer.LexError, Position{Offset:0, Line:1, Column:1}, and exact message |
| P114-03 | Keep test in module-local existing test function | Completed | Modify parser/parser_test.go only; no new test file or top-level test |
| P114-04 | Run gofmt and focused Parser test | Pending | Requires actual Go command output |
| P114-05 | Run full suite and independent Lexer / Parser coverage gate | Pending | Record actual results; 100.0% is not presumed |

## Rationale

The public ParseSource entry point promises to return lexical errors unchanged. The existing test verifies the concrete error type but not its source location or message. Strengthening that same subtest checks the complete observable error contract without duplicating coverage scenarios or creating another test function.

## Verification boundary

The edited assertion block was checked for gofmt formatting, but the repository test suite was not executed. The container has Go 1.23.2, but git ls-remote could not resolve github.com. Do not claim Go tests or coverage passed without actual command output. CI failures do not block the next increment.


## CI result — increment 114

- Test commit: `c4e31fc90873218d79dd426f8fe2ba34b60b7a5a`.
- Go CI Run `50293572178` (#1641), Job `155129544070`: completed / failure.
- Runner Diagnostic Run `50293573079` (#1255), Job `155129547908`: completed / failure.
- Jobs responses did not expose step summaries or logs; therefore this result does not establish whether Go tests ran or whether the test code passed/failed.
- Local environment has Go 1.23.2, but repository fetch via git failed because github.com DNS could not be resolved. Repository-wide gofmt, focused tests, full tests and coverage remain unverified.
