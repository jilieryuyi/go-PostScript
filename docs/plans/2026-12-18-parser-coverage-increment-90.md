# BOS reference metadata rollback — increment 90 — 2026-12-18

> Branch: `main`
> Baseline: `bc94d2fd16a35a6b856be5d756008d233ab6a19e`
> Test target: extend `TestParseBinaryObjectSequencePreservesCursorOnMaterializationFailure` in `parser/parser_test.go`.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P90-01 | Audit Type 9 payload and metadata validation | Completed | Direct malformed payload and range tests already exist |
| P90-02 | Add BOS object Length vs BinaryArrayReference.Length mismatch to parse rollback matrix | Implemented, pending execution | Malformed Type 9 record causes SyntaxError |
| P90-03 | Assert source cursor remains unchanged on metadata mismatch | Implemented, pending execution | Existing shared rollback assertions cover position and error location |
| P90-04 | Keep test in existing materialization failure matrix | Completed | No new test function or file |
| P90-05 | Run gofmt and focused Parser tests | Pending | Requires actual Go command output |
| P90-06 | Run full suite and independent Lexer / Parser coverage | Pending | Requires actual test output and coverprofiles |
| P90-07 | Verify 100.0% Lexer and Parser statement coverage | Pending | Both profiles report 100.0% |
| P90-08 | Archive plan, log, status and coverage evidence | Completed | All records committed on main |

## Implementation record

Added a malformed Type 9 record to the existing BOS materialization rollback matrix. Its object Length metadata is 2 while its BinaryArrayReference.Length is 1. The reference range itself is valid and points to an integer record, isolating the metadata-consistency validation path. The existing test asserts a SyntaxError at the BOS token position and unchanged parser cursor.

No production code changes. No new test function or test file.

## Verification boundary

Implementation is committed but not execution-verified until Go command output is available. Lexer / Parser coverprofiles have not been generated for this increment; 100.0% statement coverage remains unmeasured and unaccepted.


## CI evidence — increment 90

- Go CI Run `50286012588` (#1604), Job `155104058175`: completed/failure; Jobs API returned `steps=null`, `logs_url=null`.
- Runner Diagnostic Run `50286012664` (#1218), Job `155104056788`: completed/failure; Jobs API returned `steps=null`, `logs_url=null`.
- No Go command output or coverage artifact was exposed. Test implementation is not execution-verified; Parser/Lexer 100.0% statement coverage remains unmeasured and unaccepted.
