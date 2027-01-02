# Shared nested BOS subtree expansion — increment 88 — 2026-12-18

> Branch: `main`
> Baseline: `ed23e6a518f76a4c36c9024a1528e84e31379456`
> Scope: distinguish sharing of a nested array subtree from sharing an atomic object; verify each independent root receives a full materialization.
> Test organization: extend the existing `TestBinaryObjectNodeSharedAndCyclicReferences` in `parser/parser_test.go`.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P88-01 | Audit existing shared-reference and cycle coverage | Completed | Existing tests cover shared scalar targets, sibling expansion, mutual cycles and cycle depth |
| P88-02 | Change shared target to a nested Type 9 array | Completed | Both independent roots reference the same array record |
| P88-03 | Assert complete nested subtree expansion for each root | Implemented, pending execution | Both roots contain nested array -> integer 42 |
| P88-04 | Preserve self-cycle regression in same test | Completed | Self-referential record still terminates as a finite leaf |
| P88-05 | Keep test in existing shared/cycle function | Completed | No new test function or file |
| P88-06 | Run gofmt and focused Parser tests | Pending | Actual Go command output required |
| P88-07 | Run full tests and independent Lexer / Parser coverprofiles | Pending | Actual Go command output and coverprofiles required |
| P88-08 | Verify 100.0% Lexer and Parser statement coverage | Pending | Both totals equal 100.0% |
| P88-09 | Archive plan, log, status and coverage evidence | Completed | All records committed on main |

## Implementation record

Expanded `TestBinaryObjectNodeSharedAndCyclicReferences` so records 0 and 1 both reference record 2, which is itself a Type 9 array referencing integer record 4. Each root must independently materialize the complete nested subtree. This is stronger than sharing only an atom and catches accidental global-visited-set behavior or failure to clear sibling traversal state.

The self-cycle case remains in the same test (record 3 references itself) to retain bounded-cycle coverage.

No production code changes. No new test function or test file.

## Verification boundary

The test change is implemented but not execution-verified until a Go runner provides actual command output. Parser / Lexer coverprofiles have not been generated for this increment; 100.0% statement coverage remains unmeasured and unaccepted.


## CI evidence — increment 88

- Runner Diagnostic Run `50285373447` (#1216), Job `155101832182`: completed/failure; Jobs API returned `steps=null`, `logs_url=null`.
- Go CI Run `50285373612` (#1602), Job `155101833615`: completed/failure; Jobs API returned `steps=null`, `logs_url=null`.
- No Go command output or coverage artifact was exposed. Test implementation is not execution-verified; Parser/Lexer 100.0% statement coverage remains unmeasured and unaccepted.
