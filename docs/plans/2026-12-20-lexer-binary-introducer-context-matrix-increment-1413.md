# Increment 1413 — Exhaustive binary-introducer bytes in lexical contexts

Date: 2026-12-20
Branch: `main`

## Goal
Close the previously identified Lexer test gap for bytes 128–159: prove every binary-token introducer byte remains ordinary payload inside parenthesized strings and ordinary comment data until a line ending.

## Planned work
- [x] 1413.1 Reconfirm the gap from the existing Lexer implementation and grouped tests; no production behavior change is indicated.
- [x] 1413.2 Added one table/matrix regression test to the existing `lexer/lexer_test.go`; no new test file.
- [x] 1413.3 Added assertions for decoded string payload, exact string source text, and comment tokenization for every byte from 128 through 159.
- [ ] 1413.4 Run gofmt, focused Lexer tests, and `go test ./...` where execution is available.
- [x] 1413.5 Committed the test-only change directly to `main` (`fdda8592a19615e851a1199a5c0006522404cfe1`; intermediate test commits `066b740` and `5de8219` were corrected before finalizing the newline literal).
- [x] 1413.6 Incremental plan and repository development documents updated; final test/CI reconciliation remains open.

## Constraints
- Keep all Lexer tests grouped in `lexer/lexer_test.go`.
- No production changes unless the new regression test exposes a concrete defect.
- Do not claim hosted CI validation until the relevant run has completed.


## Hosted CI checkpoint
- CI #3591 / run ID `50606812314` targets the source-test commit and remains queued (job `156153887957`). It has no runner steps or logs yet; no test result can be inferred.
- CI #3588 was cancelled before execution after subsequent pushes superseded it.
- Continue checking #3591 before deciding whether a new source commit is necessary; avoid unnecessary pushes that cancel queued validation.
