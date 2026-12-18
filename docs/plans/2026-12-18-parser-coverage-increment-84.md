# Nested ASCII composite AST execution attributes — increment 84 — 2026-12-18

> Branch: `main`
> Baseline: `695ecc08fe400a26a24201b1879667596f99c1d1`
> Scope: audit and strengthen Parser AST execution-attribute consistency for nested ASCII arrays, procedures, and dictionaries.
> Test organization: extend the existing `TestParseASCIICompositeExecutableAttributes` in `parser/parser_test.go`.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P84-01 | Audit existing ASCII composite attribute coverage | Completed | Existing test checked only top-level [] and {} |
| P84-02 | Extend the existing test with nested arrays, procedures, and dictionaries | Implemented, pending execution | Assert executable flags throughout nested AST |
| P84-03 | Keep coverage in the existing test function and file | Completed | No new test function or test file |
| P84-04 | Review corresponding BOS composite attribute coverage | Completed | Existing BOS matrix covers executable/literal array references and atom attributes |
| P84-05 | Run gofmt and focused Parser tests | Pending | Actual Go command output required |
| P84-06 | Run full tests and independent Lexer / Parser coverprofiles | Pending | Actual Go command output and coverprofiles required |
| P84-07 | Verify 100.0% Lexer and Parser statement coverage | Pending | Both totals equal 100.0% |
| P84-08 | Archive plan, log, status and coverage evidence | Completed | All records committed on main |

## Implementation record

Expanded `TestParseASCIICompositeExecutableAttributes` from a top-level `[] {}` check into a nested source tree containing bracket arrays, procedures, and dictionaries both inside and outside procedures. Assertions cover:
- bracket arrays remain literal, including arrays nested inside procedures;
- procedures remain executable, including nested procedures;
- dictionaries constructed by `<< >>` remain literal;
- nested dictionary values preserve the execution attribute of their own object type.

No production code changes. No new test function or test file.

## Verification boundary

The test change is implemented but not execution-verified until a Go runner provides actual command output. Parser / Lexer coverprofiles have not been generated for this increment; 100.0% statement coverage remains unmeasured and unaccepted.


## CI evidence — increment 84

- Go CI Run `50284087558` (#1598), Job `155097459154`: completed/failure; Jobs API returned `steps=null`, `logs_url=null`.
- Runner Diagnostic Run `50284087507` (#1212), Job `155097457898`: completed/failure; Jobs API returned `steps=null`, `logs_url=null`.
- No Go command output or coverage artifact was exposed. Test implementation is not execution-verified; Parser/Lexer 100.0% statement coverage remains unmeasured and unaccepted.
