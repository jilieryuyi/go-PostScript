# Increment 935 — Parser runtime diagnostic fixture alignment

## Goal
Remove test-fixture failures that occur before the intended Parser diagnostic is reached, while preserving strict token source-span validation.

## Scope
- Keep tests grouped in `parser/parser_test.go`.
- Give synthetic tokens valid source spans in mismatched-closer and parser precondition fixtures.
- Align unknown-token diagnostic expectations with the stable error message format.
- Do not weaken production source-span validation merely to accommodate incomplete fixtures.
- Re-run CI and use the resulting failure list to choose the next narrow repair.

## Checklist
- [x] Review latest CI #2870 / Runner Diagnostic #2484: formatting passes; test suite and 100% coverage gate fail.
- [x] Added valid End positions to the direct composite/dictionary precondition fixtures; mismatched-closer spans were also corrected in the parallel Increment 939 work.
- [ ] Align unknown-token error expectations.
- [x] The overlapping Parser diagnostic work is consolidated in Increment 939's development-plan/status/log entries; this plan is retained as an audit trail, not a separate duplicate increment.
- [ ] CI after final test expectation correction is pending; prior CI #2870 showed Parser runtime failures and Lexer 99.4% coverage.

## Validation
Latest CI reports Lexer statement coverage 99.4% and Parser statement coverage 0.0%. Do not claim the Parser coverage target is met until measured at 100%.


## Consolidation note

This increment overlaps the concurrently archived Increment 939 Parser diagnostic work. To avoid duplicate development-plan entries, the shared work is tracked under Increment 939 in the main development plan, status, and log. The final local test expectation correction in this increment is committed as `89fc58d8c2fee95653b2297e92835e94d79e73e9`.


## CI follow-up

Go CI #2876 (`89fc58d8c2fee95653b2297e92835e94d79e73e9`) completed the formatting gate successfully but failed the full test suite and coverage gate. The previous completed coverage report (CI #2870) measured Lexer 99.4% and Parser 0.0%. Runner Diagnostic #2490 has not completed yet. The overlapping work is tracked in the concurrent Increment 939 entries; this file remains an audit trail for the local fixture edits.
