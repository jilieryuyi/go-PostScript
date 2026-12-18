# BOS recursion path ownership on successful exits — increment 96 — 2026-12-18

> Branch: `main`
> Baseline: `dfce26ca56722a35114a543e5a81b040a4fffc0d`
> Target: extend existing `TestBinaryObjectNodeCleansReferencePathAfterFailure` in `parser/parser_test.go`.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P96-01 | Review existing reference-path failure cleanup and successful cycle tests | Completed | Failure cleanup is covered; successful path restoration and caller-owned markers need explicit direct assertions |
| P96-02 | Assert a successful nested expansion removes only markers added by the call | Implemented, pending execution | Pre-existing sentinel remains and no newly visited index remains |
| P96-03 | Assert a cycle-closing successful return preserves caller-owned path markers | Implemented, pending execution | Pre-existing marker remains unchanged after finite cycle materialization |
| P96-04 | Keep regression inside existing cleanup test | Completed | No new test function/file |
| P96-05 | Run gofmt and focused Parser test | Pending | Requires actual Go command output |
| P96-06 | Run full suite and independent Lexer / Parser coverage | Pending | Requires actual test output and coverprofiles |
| P96-07 | Verify 100.0% Lexer and Parser statement coverage | Pending | Both profiles report 100.0%; otherwise document uncovered statements |
| P96-08 | Archive plan, log, status and coverage evidence | Completed | All records committed on main |

## Rationale

The recursion-path map is caller-owned state. The recursive helper must clean up only indices it inserts, both on success and error, while preserving pre-existing entries. Existing coverage asserts cleanup after a child error; this increment adds successful nested expansion and successful cycle-closure assertions.


## Implementation record

Extended existing `TestBinaryObjectNodeCleansReferencePathAfterFailure` with two successful-return cases. A normal nested array-to-scalar expansion must leave only the caller's sentinel entry in the path map. A two-node cycle that terminates through back-edge recognition must do the same. Existing failure-path assertion remains intact. No production changes or new test files.

## Verification boundary

Test code is committed but not execution-verified. No gofmt, go test, or coverprofile output is available for this increment. Lexer / Parser 100.0% statement coverage remains unmeasured and unaccepted.


## CI evidence — increment 96

- Go CI Run `50287990011` (#1610), Job `155110692317`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- Runner Diagnostic Run `50287989987` (#1224), Job `155110691959`: failure; Jobs API returned `steps=null`, `logs_url=null`; separate steps query returned an empty list.
- Neither job exposed a Go command step or test output. Regression remains execution-unverified; runner/infrastructure failure does not block further development. No test pass is claimed.
