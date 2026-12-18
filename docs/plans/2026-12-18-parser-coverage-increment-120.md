# Procedure parser cursor and depth transaction — increment 120 — 2026-12-18

Branch: main
Baseline: increment 119 documentation commit `bfbf5928da348cf4ab9bcb396da366da575b37dc`

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P120-01 | Audit composite rollback / commit matrices | Completed | Array and Dictionary are covered; Procedure is missing from both direct composite transaction tables |
| P120-02 | Add Procedure failure rollback cases | Completed | Cover direct failure and nested Procedure failure; assert cursor and depth restoration |
| P120-03 | Add Procedure success commit case | Completed | Assert closing token is consumed and depth restored |
| P120-04 | Reuse parser/parser_test.go | Completed | Extend existing tables; no new test file |
| P120-05 | Run gofmt, focused Parser test, full suite and coverage gate | Pending | Requires actual Go command output |

## Rationale

Parser transaction tests already cover arrays and dictionaries extensively, including nested rollback. Procedure composites share `parseComposite` but are not represented in the dedicated rollback and commit tables. Extend those existing tables to explicitly lock down the Procedure branch.

## Implementation

Extended the existing `TestCompositeParsersRollbackCursorOnFailure` table with a Procedure child failure. Extended `TestCompositeParsersCommitCursorOnSuccess` with a successful Procedure. Extended `TestNestedCompositeFailureRollsBackEveryEnclosingCursor` with a nested Procedure failure. The assertions verify cursor rollback / commit and composite depth restoration. No new test file was added.

## Verification boundary

Do not claim Go tests or coverage passed without actual execution output.

## CI result — increment 120

- Test commit: `5980cb3f6a14188f6471b10abc896877f50c2b07`.
- Go CI Run `50295026034` (#1647), Job `155134505253`: completed / failure; `steps=null`.
- Runner Diagnostic Run `50295025915` (#1261), Job `155134479112`: completed / failure; `steps=null`.
- No step output was exposed; workflow failure does not establish whether Go tests ran or whether the change passed.
- Focused Parser test, gofmt, `go test ./...`, and Lexer / Parser coverage remain unexecuted; 100.0% remains unmeasured.
