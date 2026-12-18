# Parser dictionary rollback invariants — increment 21 — 2026-12-18

> Branch: `main`
> Baseline: `4bf2db68ba6dbd2594fc37588e23253b1a97651b`
> Scope: parser error-path state restoration for dictionary parsing.
> Test organization: extend `parser/parser_test.go` only.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P21-01 | Audit parseDictionary cursor/depth rollback and nested parseObject propagation | Completed (static review) | Error defer restores entry cursor and depth |
| P21-02 | Cover mismatched closer rollback | Implemented, pending execution | SyntaxError returned; cursor and depth return to entry values |
| P21-03 | Cover nested unterminated composite rollback | Implemented, pending execution | Child and dictionary rollback compose; cursor/depth restored |
| P21-04 | Keep Parser tests consolidated | Completed | Only parser/parser_test.go changes |
| P21-05 | Run gofmt and go test ./parser ./... | Pending | Requires an available Go runner |
| P21-06 | Generate parser.cover and verify 100.0% | Pending | Actual go tool cover -func report required |
| P21-07 | Update rolling coverage/status/log records | Completed | Archive implementation and CI evidence |

## Verification boundary

This increment targets a concrete parser state invariant, not a claimed uncovered statement. Static review is not coverage evidence. Tests remain unverified until a Go command actually runs and produces output. CI allocation failures do not block further development.

## Implementation record

- Added `TestParseDictionaryFailuresRestoreCursorAndDepth` to the existing `parser/parser_test.go`.
- Cases cover a mismatched closer, an unterminated nested array (child parser advances before failing), and a dictionary stream missing EOF.
- Each case asserts a `*SyntaxError` and exact restoration of the parser's entry cursor and nesting depth.
- No production parser code changed and no new test file was created.
- Test commit: `eb757ad3c620249725ac1f6753aaace1bfe93395`.
- Test state: written, pending actual execution; no coverage percentage is inferred.

## CI evidence

- Go CI Run `50282129628` (#1592), Job `155090803398`: failure; Jobs API returned `steps=null`, `logs_url=null`.
- Runner Diagnostic Run `50282129663` (#1206), Job `155090803354`: failure; Jobs API returned `steps=null`, `logs_url=null`.
- No Go command execution evidence is available. The new tests remain written/pending execution; the runner failure is not evidence of a source test failure.
