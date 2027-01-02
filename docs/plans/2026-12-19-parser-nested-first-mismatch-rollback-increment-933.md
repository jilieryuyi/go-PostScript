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
- [x] - [x] Retrieved workflow job logs: Go CI #2827 exposed a parser test composite-literal syntax error at `parser/parser_test.go:5184` and an independent lexer test illegal rune literal at `lexer/lexer_test.go:4718`; build also reports `BinaryObjectSequence` redeclared between `lexer/lexer.go` and `lexer/binary.go`. Runner Diagnostic #2441 confirms the same parser/lexer compile blockers; lexer coverage profile was 0.0% because package setup failed.
- [x] Fixed the two missing trailing commas in the existing binary-object parser test composite literals; follow-up commit `9f4a9fbdccd9614fb392415302a92c118b9d76b0`.
- [x] Normalized repeated blank lines before test functions in follow-up commit `c1d4ce4aee3ceb58953be82eef2d90a0c30caddd`.
- [ ] No CI rerun was reported for the follow-up fixes.
- [ ] Run Go formatting/tests only if a Go runtime is available.

## Validation
Do not claim tests or coverage passed without execution.
