# Shared BOS token AST independence — increment 92 — 2026-12-18

> Branch: `main`
> Baseline: `85528a43a07692686dae7a50dccf61608d787b6b`
> Test target: extend `TestNewPreservesSharedBinarySequenceIdentityAcrossTokens` in `parser/parser_test.go`.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P92-01 | Audit shared BinaryObjectSequence token snapshot coverage | Completed | Existing test proves one detached cloned sequence is shared by token values |
| P92-02 | Parse both tokens that reference the same cloned sequence | Implemented, pending execution | Parser produces two top-level array nodes |
| P92-03 | Assert each materialized subtree contains the expected integer | Implemented, pending execution | Both AST roots initially contain integer 7 |
| P92-04 | Mutate one materialized AST leaf | Implemented, pending execution | The other AST remains unchanged, proving materialization isolation |
| P92-05 | Keep regression in existing Parser test function/file | Completed | No new test function or test file |
| P92-06 | Run gofmt and focused Parser tests | Pending | Requires actual Go command output |
| P92-07 | Run full suite and independent Lexer / Parser coverage | Pending | Requires actual test output and coverprofiles |
| P92-08 | Verify 100.0% Lexer and Parser statement coverage | Pending | Both profiles report 100.0% |
| P92-09 | Archive plan, log, status and coverage evidence | Completed | All records committed on main |

## Implementation record

Extended the existing shared-sequence snapshot test. Two token entries point to the same caller-owned BinaryObjectSequence; New must preserve shared identity in its detached snapshot. The parser is then asked to parse both tokens. The test checks that both roots materialize the expected array/integer subtree and that mutating one AST leaf does not mutate the other AST.

This distinguishes two intentionally different identity contracts: token snapshot cloning preserves shared BinaryObjectSequence identity, while each AST materialization is independent. No production code changes and no new test function or file.

## Verification boundary

The test code is committed but not execution-verified until Go command output is available. Lexer / Parser coverprofiles have not been generated for this increment; 100.0% statement coverage remains unmeasured and unaccepted.

## CI evidence

Pending inspection of the workflow runs associated with the implementation commit. Runner-startup failures are recorded as infrastructure evidence and do not block the next development increment; they are not test-pass evidence.


## CI evidence — increment 92

- Go CI Run `50286892316` (#1606), Job `155106984111`: failure; Jobs API returned `steps=null`, `logs_url=null`; a separate steps query returned an empty list.
- Runner Diagnostic Run `50286892343` (#1220), Job `155106983440`: failure; Jobs API returned `steps=null`, `logs_url=null`; a separate steps query returned an empty list.
- Neither job exposed a Go command step or test output. The implementation remains execution-unverified; this runner/infrastructure failure does not block subsequent development. No test pass is claimed.
