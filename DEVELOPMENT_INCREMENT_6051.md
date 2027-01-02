# Development Increment 6051 — PDF scanner cancellation regressions

## Changes
- Added focused regressions proving the PDF stream-dictionary scanner observes context cancellation while traversing long comments, literal strings, and hexadecimal strings.
- Each fixture exceeds the scanner's periodic cancellation-check interval and asserts the exact cancellation result.
- No production behavior changed; this locks down the cancellation guarantees introduced in Increment 6050.

## Validation
The root `debug.log` remains the historical Increment 6005 output and does not validate this regression. Go tests cannot be executed through the GitHub editing connection.

Focused command:
`go test ./render -run '^TestPDFStreamKeywordScannerHonorsCancellationInLongLexicalValues$' -count=1`

**Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**
