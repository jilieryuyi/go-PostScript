# Development Increment 6052 — verify cancellation inside lexical scans

## Changes
- Corrected the Increment 6051 cancellation regression so its synthetic context remains active through the scanner's initial trivia check.
- Cancellation now occurs on the next context check, at the scanner's 4096-byte checkpoint while traversing each long comment, literal string, and hexadecimal string.
- Asserted exactly two context checks, proving the test reaches the intended in-scan cancellation point rather than only testing entry cancellation.

## Validation
The root `debug.log` remains the historical Increment 6005 output and does not validate this test. Go tests cannot be executed through the GitHub editing connection.

Focused command:
`go test ./render -run '^TestPDFStreamKeywordScannerHonorsCancellationInLongLexicalValues$' -count=1`

**Status: TEST CORRECTION COMMITTED / LOCAL VALIDATION PENDING.**
