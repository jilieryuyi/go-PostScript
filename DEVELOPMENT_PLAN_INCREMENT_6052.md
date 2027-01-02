# Development Plan Delta — Increment 6052

Correct the scanner cancellation test's synthetic context timing: allow the initial trivia scan to complete, then cancel at the next periodic context check inside the long lexical value. This makes the test exercise cancellation during scanning rather than before scanning starts.

Focused validation:
`go test ./render -run '^TestPDFStreamKeywordScannerHonorsCancellationInLongLexicalValues$' -count=1`

Local validation remains pending.
