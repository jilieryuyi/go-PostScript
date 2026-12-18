# Array token depth-limit cursor rollback — increment 86 — 2026-12-18

> Branch: `main`
> Baseline: `ad5bb13dc3da3e40bc981d030d63a76286114076`
> Scope: verify BOS and homogeneous-number array tokens rejected at the parser's composite depth limit do not advance the cursor or mutate depth.
> Test organization: extend the existing `TestParseObjectPreservesCursorOnInvalidArrayPayloads` in `parser/parser_test.go`.

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| P86-01 | Audit existing Parser rollback and depth-limit matrices | Completed | Composite, dictionary, BOS materialization, and nested rollback cases already exist |
| P86-02 | Add valid BOS token rejected exactly at max depth | Implemented, pending execution | Error returned; cursor and depth unchanged |
| P86-03 | Add valid homogeneous-number array token rejected exactly at max depth | Implemented, pending execution | Error returned; cursor and depth unchanged |
| P86-04 | Keep both cases in existing array-payload rollback table | Completed | No new test function or test file |
| P86-05 | Run gofmt and focused Parser tests | Pending | Actual Go command output required |
| P86-06 | Run full tests and independent Lexer / Parser coverprofiles | Pending | Actual Go command output and coverprofiles required |
| P86-07 | Verify 100.0% Lexer and Parser statement coverage | Pending | Both totals equal 100.0% |
| P86-08 | Archive plan, log, status and coverage evidence | Completed | All records committed on main |

## Implementation record

Extended `TestParseObjectPreservesCursorOnInvalidArrayPayloads` with two valid payloads whose parser depth is already equal to maxDepth:
- a BOS sequence containing one valid integer record;
- a homogeneous-number array containing one valid integer element.

Both cases exercise the early depth guard rather than malformed-payload validation. The shared assertions verify that parsing fails without advancing `pos` or changing `depth`.

No production code changes. No new test function or test file.

## Verification boundary

The test change is implemented but not execution-verified until a Go runner provides actual command output. Parser / Lexer coverprofiles have not been generated for this increment; 100.0% statement coverage remains unmeasured and unaccepted.


## CI evidence — increment 86

- Go CI Run `50284659037` (#1600), Job `155099403301`: completed/failure; Jobs API returned `steps=null`, `logs_url=null`.
- Runner Diagnostic Run `50284659511` (#1214), Job `155099401371`: completed/failure; Jobs API returned `steps=null`, `logs_url=null`.
- No Go command output or coverage artifact was exposed. Test implementation is not execution-verified; Parser/Lexer 100.0% statement coverage remains unmeasured and unaccepted.
