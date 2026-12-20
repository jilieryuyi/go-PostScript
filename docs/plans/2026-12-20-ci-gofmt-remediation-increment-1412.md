# Increment 1412 — CI gofmt remediation

Date: 2026-12-20
Branch: `main`

## Goal
Repair the exact formatting failures reported by hosted CI #3586 without changing test semantics or adding test files, then obtain a clean replacement CI run.

## Evidence from CI #3586
- The formatting gate reported exactly two files: `lexer/lexer_test.go` and `parser/parser_test.go`.
- `lexer/lexer_test.go`: one test block contains multiple statements on one line and a compact `if/else` statement.
- `parser/parser_test.go`: four gofmt-only alignment/anonymous-struct layout hunks around lines 30708–30834.
- The normal `go test ./...` stage was skipped because the formatting step failed.
- Independent checks did run and pass: Lexer 745/745 statements (100.0%), Parser 712/712 statements (100.0%), `go test -race ./...`, all three configured fuzz targets, and `go vet ./...`.

## Planned work
- [x] 1412.1 Retrieve and inspect the completed CI #3586 job logs and exact gofmt diffs.
- [x] 1412.2 Applied only the reported gofmt changes to lexer/lexer_test.go and parser/parser_test.go.
- [x] 1412.3 Reviewed the exact formatting hunks: no test behavior or production code changes.
- [x] 1412.4 Committed formatting-only repairs to main: d8cc591 (Lexer tests) and 5cc3302 (Parser tests).
- [ ] 1412.5 Inspect the replacement CI through completion; confirm formatting, `go test ./...`, coverage, race, fuzz, and vet.
- [x] 1412.6 Record the current checkpoint in the repository development plan/status/log; final validation remains open.

## Constraints
- No production code changes in this increment.
- Keep tests grouped in `lexer/lexer_test.go` and `parser/parser_test.go`.
- Do not claim success for skipped or unexecuted CI stages.


## Replacement CI checkpoint
- CI #3587 for the first formatting commit was superseded/cancelled by the subsequent Parser test formatting commit.
- CI #3588 / run ID `50606408884` is pending for the latest formatting commit; validation remains open until the latest run completes.


## Superseded-run checkpoint
- CI #3588 (run ID `50606408884`) was subsequently observed as `cancelled` after later commits superseded its queued job; it never produced runner steps or logs.
- Do not treat #3588 as a successful validation. The next eligible push must provide the replacement validation run.
