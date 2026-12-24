# Increment 3622 — Correct opaque-payload CRLF line-position expectation

## Goal
Correct the lexer regression fixture so its expected position reflects both the CRLF consumed inside the opaque binary payload and the distinct LF byte immediately following that payload.

## Diagnosis
The fixture contains payload bytes CR LF NUL NUL and then appends another LF followed by the name x. The CRLF is wholly inside the payload and advances to line 2; the appended LF is a separate line ending and advances to line 3, column 1. The previous expectation of line 2, column 3 incorrectly treated the post-payload LF as ordinary horizontal input.

## Changes
- Renamed the case to make the trailing LF explicit.
- Changed the expected following-name position to line 3, column 1.
- Retained the separate boundary-split case where a payload-ending CR and the following LF form one CRLF pair.
- Reused lexer/lexer_test.go; no production change and no new test file.

## Validation
- Full-suite run reported one failure in this fixture; no fresh full-suite pass is claimed.
- Await user-reported `go test ./... -json -timeout=300s` after this correction.
- CI is intentionally ignored.

## Progress
IMPLEMENTED / 90% — validation pending.
