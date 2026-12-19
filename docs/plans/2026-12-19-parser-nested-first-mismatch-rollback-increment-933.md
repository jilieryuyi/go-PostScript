# Increment 933 — nested first-mismatch precedence and rollback

## Goal
Exercise crossed composite closers at multiple nesting depths and ensure the first structural mismatch remains the diagnostic boundary even when additional closers follow.

## Scope
- Extend existing `parser/parser_test.go`; do not create another test file.
- Cover a mismatch inside nested array/procedure/dictionary combinations.
- Assert exact offending token and source position, nil partial Program, full cursor/depth rollback, and cached error stability.
- No production changes unless a concrete defect is demonstrated.

## Checklist
- [x] Inspect current crossed-closer tests and parser rollback expectations.
- [x] Added `TestParseNestedFirstMismatchedCloserWinsAndRollsBack` to `parser/parser_test.go`.
- [ ] Update development plan, status, log, and this increment plan.
- [x] Checked Go CI #2827: formatting failed, so test execution was skipped; coverage gate, race, fuzz, and vet steps also failed. Runner Diagnostic #2441 completed with test-suite failure and 100% lexer/parser coverage-gate failure. Logs were unavailable; root cause remains undetermined.
- [x] Normalized repeated blank lines before test functions in `parser/parser_test.go` in follow-up commit `c1d4ce4aee3ceb58953be82eef2d90a0c30caddd`; no rerun was reported for this follow-up commit.
- [ ] Run Go formatting/tests only if a Go runtime is available.

## Validation
Do not claim tests or coverage passed without execution.
