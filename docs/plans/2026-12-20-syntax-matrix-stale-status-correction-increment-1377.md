# Increment 1377 — Syntax matrix stale-status correction

Date: 2026-12-20
Branch: `main`
Source code unchanged.

## Evidence

- CI #3528 (source `3f835d4`) ran Lexer and Parser statement coverage gates at 100.0%, plus lexer/parser fuzz and vet successfully.
- Its ordinary and Race test suites failed on the same W-rooted test-helper assertion. The helper was corrected in source commit `a58e0b30`.
- CI #3529 for `a58e0b30` remains queued and has no Runner steps.
- The syntax matrix still contained several initial-baseline statements that implied coverage had never been measured or tests had never run. Those statements conflicted with the dated evidence snapshot already present at the end of the document.

## Incremental plan

| Item | Work | Status |
|---|---|---|
| 1377.1 | Reconfirm CI #3528/#3529 evidence and main SHA | [x] Complete |
| 1377.2 | Locate stale initial-baseline claims in syntax matrix | [x] Complete |
| 1377.3 | Replace stale current-tense claims with historical/contextual wording | [x] Complete |
| 1377.4 | Preserve distinction between Go statement coverage and PLRM conformance | [x] Complete |
| 1377.5 | Update cumulative plan/status/log | [ ] In progress |
| 1377.6 | Continue source regression matrix once #3529 is no longer queued | [ ] Blocked |

## Change summary

Updated `docs/SYNTAX_SUPPORT.md`:
- Top-level status now reports measured Go coverage and outstanding language conformance.
- Initial implementation note explicitly identifies itself as historical.
- Parser coverage note records 100.0% statement coverage and the test-helper failure/fix state.
- Final baseline paragraph now points to the dated current snapshot and queued validation.

No tests were run because this was a documentation-only change. No test result is implied.
