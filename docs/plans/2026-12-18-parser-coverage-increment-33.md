# Parser homogeneous-array enclosing-depth matrix — increment 33 — 2026-12-18

> Branch: `main`
> Scope: test the shared composite-depth budget across array, procedure, and dictionary parents.
> Test organization: extend the existing `parser/parser_test.go`; do not add a test file.

## Work items

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P33-01 | Audit depth accounting for homogeneous-number-array AST nodes | Completed (static audit) | Homogeneous arrays consume one composite level |
| P33-02 | Cover homogeneous array nested in an ASCII array | Completed (existing case retained) | Depth 1 rejects; depth 2 accepts |
| P33-03 | Cover homogeneous array nested in an ASCII procedure | Completed (test added) | Depth 1 rejects; depth 2 accepts |
| P33-04 | Cover homogeneous array nested in an ASCII dictionary | Completed (test added) | Depth 1 rejects; depth 2 accepts |
| P33-05 | Keep all cases in the Parser module test file | Completed | Reuse `parser/parser_test.go` |
| P33-06 | Execute Parser tests and produce Parser coverprofile | Pending | Requires an allocated Go Actions runner |
| P33-07 | Update rolling development records | Completed | Increment 33 archived |

## Rationale

The existing `TestParseHomogeneousArrayHonorsEnclosingCompositeDepth` checked only an ASCII array parent. Parser depth is maintained separately by `parseComposite` (array/procedure) and `parseDictionary`; a table-driven regression now checks all three parent constructs against the same depth budget. No production behavior is changed.

## Verification boundary

Source and test changes are committed and read back from GitHub. Go tests and coverprofile are pending because recent Actions jobs fail before runner allocation (`runner_id=0`, `steps=[]`). No coverage percentage is claimed. Lexer / Parser 100% statement coverage remains unmeasured and unaccepted.


### Formatting and runner update

- Normalized the dictionary closing-delimiter byte literal in `parser/parser_test.go` for gofmt consistency (commit `dccd089d9a155a5ba62380fc8cf937b86b0a4ca9`).
- Runner Diagnostic #837 completed before runner allocation (`runner_id=0`, `steps=[]`). Go CI #1420 was queued at the last status check; no test result is available yet.
