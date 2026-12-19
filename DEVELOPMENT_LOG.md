# Development Log

## 2026-12-20 — Increment 1047: Concurrent BOS Resolver panic isolation

- Archived plan: `docs/plans/2026-12-20-parser-concurrent-bos-panic-increment-1047.md`.
- Added `TestParserConcurrentBOSMidResolutionPanicIsCached` to the existing `parser/parser_test.go`; no new test file or production-code change.
- Test covers 32 concurrent callers sharing one Parser, a successful first BOS name resolution, a panic on the second name, nil Program for all callers, shared cached error identity, original panic value, exactly-once ordered Resolver calls, restored depth, and no replay after caching.
- Test commits: `56cb968596f2ecfdd8131f2b84b2dab72de90a81`, `77ca018623dabff7fb21c393483693b683fbe0f6`.
- Validation: gofmt, focused/full tests, race, vet, and coverage have not been executed for this increment; no pass is claimed.
- CI: prior Go CI #3132 (`50518636073`) failed formatting, skipped tests, failed coverage enforcement after the skipped tests, failed race, failed Parser source fuzz, failed arbitrary-token-stream fuzz, and failed go vet; Lexer grammar fuzz passed. Logs could not be retrieved (BlobNotFound); exact diagnostics remain unknown. The latest Increment 1047 test commit triggered Go CI #3134 (`50518879146`, pending with one queued test job) and Runner Diagnostic #2748 (`50518879178`, queued with one validation job); neither has produced steps/logs or validation results yet.
- Next: obtain fresh CI evidence for Increment 1047, fix only confirmed defects, then continue Parser source-position/EOF or Lexer coverage work without adding scattered test files.
