# Development Increment 6060

## PDF stream scanner cancellation

- Fixed `skipPDFTriviaContext` to check `ctx.Err()` before examining input, so an already-canceled context is not ignored when the first byte is non-trivia.
- Added `TestPDFStreamKeywordScannerHonorsPreCanceledContext` to verify the PDF stream keyword scanner propagates cancellation on a short dictionary input.
- The root `debug.log` remains stale Increment 6005 output and does not validate this change.
- Tests were not run in the GitHub editing environment.

Focused verification command:

`go test ./render -run '^(TestPDFStreamKeywordScannerHonorsPreCanceledContext|TestPDFStreamKeywordIgnoresDictionaryPayloadDelimiters)$' -count=1`
