# Lexer binary-token error recovery — Increment 182

Date: 2026-12-18
Branch: main
Base code commit: f5850b293ad4d8bfb186892df8ffb6fbc47a964a

## Goal
Extend the existing grouped Lexer recovery matrix for a binary-token failure branch that consumes a complete homogeneous-array header before rejecting the representation. Verify that the next scan begins at the first unconsumed byte and retains exact source positions.

| ID | Work item | Status | Acceptance |
|---|---|---|---|
| L182-01 | Review existing binary-token error recovery cases | Completed | Existing test covered Boolean, system-name, fixed-point header, and unsupported user-name errors; homogeneous-array representation rejection was absent from the recovery matrix |
| L182-02 | Add homogeneous-array invalid-representation recovery case | Completed (written) | Type 149 with reserved representation 50 consumes introducer plus 3-byte header; following Name `tail` starts at byte offset 4 |
| L182-03 | Keep tests grouped by module | Completed | Extend existing `TestLexBinaryTokenErrorsLeaveDeterministicNextState` in `lexer/lexer_test.go`; no new test file |
| L182-04 | Archive plan, status, and development log | Completed | Incremental plan and tracking documents updated |
| L182-05 | Run gofmt and focused Lexer test | Pending | Requires actual Go execution; do not infer success from source review |
| L182-06 | Run `go test ./...` and independent coverage gate | Pending | Record actual command output and Lexer/Parser percentages |
| L182-07 | Race, Fuzz, and Vet | Pending | Execute after ordinary tests become available |

## Implementation
- Extended `TestLexBinaryTokenErrorsLeaveDeterministicNextState` with a reserved homogeneous-number-array representation case.
- The malformed Type 149 token is `{149, 50, 0, 1, 't', 'a', 'i', 'l'}`.
- The scanner reads the 3-byte homogeneous-array header, rejects representation 50, and leaves the following ASCII name available at offset 4.
- No production code changed; no additional test file or top-level test function was added.

## Verification
- Source edit committed as `f5850b293ad4d8bfb186892df8ffb6fbc47a964a`.
- gofmt, focused tests, `go test ./...`, coverage, Race, Fuzz, and Vet have not been executed in this environment. This increment is written but execution-unverified.
- CI failures without step logs remain infrastructure evidence only and do not block the next increment.


## CI evidence

- Go CI Run `50310799112` (#1726), Job `155188241864`: failure; no steps, no log URL, separate steps query empty, log download `BlobNotFound`.
- Runner Diagnostic Run `50310799118` (#1340), Job `155188241272`: failure; no steps, no log URL, separate steps query empty, log download `BlobNotFound`.
- No Go test output is available. The failure is not attributed to the test change; execution remains unverified and work continues.
