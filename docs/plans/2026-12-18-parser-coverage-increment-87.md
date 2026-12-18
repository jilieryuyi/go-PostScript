# Nested BOS reference-path unwind — increment 87 — 2026-12-18

> Branch: `main`
> Baseline: `aed1adbab7bd21ad22f0dc5f2c3c47e8983708af`
> Scope: exercise recursive reference-path cleanup when an earlier sibling subtree succeeds and a later sibling subtree fails.
> Test organization: extend the existing `TestBinaryObjectNodeRestoresReferencePathAfterChildFailure` in `parser/parser_test.go`.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P87-01 | Audit BOS recursion, cycle/depth checks and path cleanup tests | Completed | Existing cycle, depth, nil-path and simple child-failure coverage reviewed |
| P87-02 | Build a root array with two nested sibling branches | Completed | First nested branch succeeds; second branch fails at its leaf |
| P87-03 | Assert all recursion-path entries are unwound | Implemented, pending execution | Caller path map is empty after nested branch failure |
| P87-04 | Repair the failing leaf and retry using the same path map | Implemented, pending execution | Retry succeeds and produces both expected branches |
| P87-05 | Keep coverage in the existing focused test | Completed | No new test function or file |
| P87-06 | Run gofmt and focused Parser tests | Pending | Actual Go command output required |
| P87-07 | Run full tests and independent Lexer / Parser coverprofiles | Pending | Actual Go command output and coverprofiles required |
| P87-08 | Verify 100.0% Lexer and Parser statement coverage | Pending | Both totals equal 100.0% |
| P87-09 | Archive plan, log, status and coverage evidence | Completed | All records committed on main |

## Implementation record

Expanded the existing reference-path restoration test into a multi-level, two-sibling graph:
- root Type 9 array references two nested Type 9 arrays;
- the first nested branch materializes a valid integer leaf;
- the second nested branch reaches a malformed integer leaf and fails;
- the caller-supplied path map must be empty after unwinding;
- after repairing the failing leaf, the same path map is reused and both branches must materialize correctly.

No production code changes. No new test function or test file.

## Verification boundary

The test change is implemented but not execution-verified until a Go runner provides actual command output. Parser / Lexer coverprofiles have not been generated for this increment; 100.0% statement coverage remains unmeasured and unaccepted.


## CI evidence — increment 87

- Go CI Run `50285042737` (#1601), Job `155100704065`: completed/failure; Jobs API returned `steps=null`, `logs_url=null`.
- Runner Diagnostic Run `50285042522` (#1215), Job `155100702066`: completed/failure; Jobs API returned `steps=null`, `logs_url=null`.
- No Go command output or coverage artifact was exposed. Test implementation is not execution-verified; Parser/Lexer 100.0% statement coverage remains unmeasured and unaccepted.
