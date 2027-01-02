# Development Increment 6061

## PDF stream keyword token boundaries

- Extended `TestPDFStreamKeywordScannerRejectsInvalidKeywordBoundaries` to cover a `stream` keyword with a regular-character suffix and a missing EOL after the keyword.
- Kept the dictionary-close/keyword adjacency case out of the rejection set: PDF delimiter tokenization can separate `>>` from `stream` without an intervening whitespace byte, so it should not be rejected on that basis alone.
- The root `debug.log` remains stale Increment 6005 output; it does not validate the current tests.
- Tests were not run in this GitHub editing environment.

Focused verification command:

`go test ./render -run '^(TestPDFStreamKeywordScannerRejectsInvalidKeywordBoundaries|TestPDFStreamKeywordIgnoresDictionaryPayloadDelimiters|TestPDFStreamKeywordScannerHonorsPreCanceledContext)$' -count=1`
