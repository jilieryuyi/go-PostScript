# Development Increment 6063

Extended the nested-container validation introduced in Increment 6062 to the shared top-level PDF dictionary key scanner. The scanner now records the array-depth baseline for each dictionary frame, rejects dictionary closes at a different array depth, and rejects unmatched array closes. This prevents malformed nested dictionary structure from influencing top-level /Length, /Filter, or other key lookups.

Regression coverage includes valid nested dictionaries inside arrays and malformed nested/outer dictionary closures before their arrays close.

- Production commit: aa92dc03ab9748b13196c409aacfca3e37a88b0a
- Test commit: 6f250875c940b011998e4845335d14ef3dcb93a6
- Focused test command: go test ./render -run '^(TestPDFTopLevelDictionaryKeyScannerContainerBoundaries|TestPDFStreamKeywordIgnoresDictionaryPayloadDelimiters)$' -count=1
- Tests were not run in this environment. The root debug.log remains stale Increment 6005 output.
