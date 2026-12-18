# Parser BOS empty-name payload boundaries — increment 40 — 2026-12-18

> Branch: main
> Scope: validate zero-byte name payload handling across ordinary names, resolved system-name sentinel records, and unresolved encoded system names.
> Test organization: extend parser/parser_test.go; no new test files.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P40-01 | Audit existing Type 3 / Type 6 name-length coverage | Completed | Non-empty UTF-8, sentinel mismatch, and ordinary length mismatch already covered |
| P40-02 | Add zero-byte ordinary name cases | Completed | Type 3 empty literal name and Type 6 empty immediately evaluated name materialize |
| P40-03 | Add zero-byte resolved system-name sentinel cases | Completed | Type 3 executable/literal and Type 6 resolved name preserve their classifications |
| P40-04 | Add zero-byte unresolved encoded system-name case | Completed | Type 3 EncodedSystemName{} with 0xffff sentinel remains EncodedName and executable |
| P40-05 | Keep test suite consolidated | Completed | Reuse parser/parser_test.go |
| P40-06 | Run Parser tests and generate coverprofile | Pending | Requires an allocated Go Actions runner or local execution |
| P40-07 | Archive plan and rolling records | Completed | Increment 40 recorded |

## Verification boundary

The test source and documentation are committed and read back from GitHub. Go tests and coverprofile have not run. Lexer / Parser 100% statement coverage remains unmeasured and unaccepted.


## Runner outcome and review correction

- Go CI #1427 (run 50256220436) failed before runner allocation; Jobs API reports runner_id=0 and steps=[]. No Go test or coverprofile command ran. P40-06 remains pending.
- Review correction: the zero-length ordinary Type 3 case is explicitly named "empty ordinary literal name" to match its default Executable=false metadata. This is a test-label clarification only.
