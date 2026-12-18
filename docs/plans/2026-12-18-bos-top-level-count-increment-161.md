# BOS top-level count extreme boundaries — Increment 161

Date: 2026-12-18
Branch: main

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P161-01 | Audit BOS header count decoding | Completed | Wire count is uint8 or uint16 before conversion to int |
| P161-02 | Audit parser top-level count validation | Completed | Reject count < 1 or count > object count before iterating |
| P161-03 | Add machine-int boundary regression | Completed | MaxInt and MinInt counts rejected without count-driven allocation/iteration |
| P161-04 | Verify diagnostics | Completed | SyntaxError message and token source position asserted |
| P161-05 | Keep tests colocated and archive | Completed | Reuse parser/parser_test.go and update project tracking |
| P161-06 | Run formatting and Go validation suite | Pending | Execute gofmt, focused/full tests, race/vet and coverage in a Go-enabled environment |

## Findings

The BOS header count has a bounded wire representation: one-byte count in the short header, or uint16 in the extended header. The parser also validates manually constructed token payloads using TopLevelCount < 1 || TopLevelCount > len(Objects) before entering the root loop. It does not allocate based on the untrusted count. No production change was indicated.

## Regression coverage

Added TestParseBinaryObjectSequenceRejectsExtremeTopLevelCounts with MaxInt and an empty object table, MinInt and an empty object table, and MaxInt with a one-record object table.

Each case asserts the invalid-payload SyntaxError and exact token position. The test is colocated in parser/parser_test.go.

## Verification

Test commit: 5d400ed551f76cc3e796d474d5002f97952d45de.

The GitHub integration can commit and inspect files but did not execute Go commands. Formatting, focused/full tests, race/vet, and coverage remain pending. No CI success is claimed.