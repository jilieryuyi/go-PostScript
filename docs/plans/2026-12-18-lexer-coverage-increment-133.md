# Lexer hexadecimal primitive boundaries — increment 133 — 2026-12-18

Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| L133-01 | Audit existing hexadecimal helper tests | Completed | Existing TestHexDecode covers uppercase conversion, one valid decode, one invalid low nibble, and short/excess input; lowercase identity and helper boundaries are not explicit |
| L133-02 | Expand the existing TestHexDecode for isHex, hexValue, and lower | Planned | Cover decimal and both-case A–F, invalid neighbors, all 16 nibble mappings, uppercase conversion, and unchanged bytes |
| L133-03 | Expand hexDecode success/error boundaries | Planned | Empty input succeeds; invalid high and low nibble are independently rejected; short/excess input remains rejected |
| L133-04 | Keep all tests in lexer/lexer_test.go | Planned | Extend existing test function; no new test file and no production code change |
| L133-05 | Archive plan, status, log, and coverage note | Planned | Increment 133 linked and recorded in development and Lexer/Parser coverage documents |
| L133-06 | Run gofmt, focused Lexer tests, full suite, and coverage gate | Pending | Record actual command output only; CI failure does not block further implementation |

## Verification boundary

No Go command has been run for this increment at planning time. Prior CI runs have failed before exposing useful job steps, and a previous local clone attempt failed on GitHub DNS. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.
