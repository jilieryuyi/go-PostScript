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
- [ ] 1412.2 Apply only the reported gofmt changes to the two existing grouped test files.
- [ ] 1412.3 Review the exact diff to confirm no test behavior or production code changes.
- [ ] 1412.4 Commit the formatting-only repair to `main`.
- [ ] 1412.5 Inspect the replacement CI through completion; confirm formatting, `go test ./...`, coverage, race, fuzz, and vet.
- [ ] 1412.6 Update this plan and the repository development plan/status/log with the verified result.

## Constraints
- No production code changes in this increment.
- Keep tests grouped in `lexer/lexer_test.go` and `parser/parser_test.go`.
- Do not claim success for skipped or unexecuted CI stages.
