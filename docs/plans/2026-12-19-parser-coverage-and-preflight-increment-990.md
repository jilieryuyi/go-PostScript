# Increment 990 — Close Parser preflight fixture gaps and one uncovered statement

- [x] Inspect Go CI #3045 (Run 50505397347) and download its coverage and diagnostic artifacts.
- [x] Calculate statement coverage from the downloaded profiles: Lexer 690/690 (100%); Parser 660/661 (99.8487%, displayed by Go as 99.8%).
- [x] Locate the only uncovered Parser statement: the `validateStructuralTokenPayload` error branch in `Parser.parseObject`.
- [x] Add a direct `parseObject` regression for a structural delimiter token carrying an invalid non-nil payload, including error position and unchanged parser state.
- [x] Align fuzz regression expectations with whole-stream preflight: malformed late atom payloads leave the real parser cursor at zero, including nested composites and cached failures.
- [x] Repair configured-depth fuzz token positions so adjacent token byte offsets and columns are consistent; this removes coordinate-validation errors that masked depth behavior.
- [ ] Inspect Go CI #3047 (Run 50505795532) for the new Parser tests and the remaining package failures.
- [ ] Fix remaining Parser BOS graph/materialization, character-data, source-coordinate, and resolver parity regressions based on the new run's exact diagnostics.
- [ ] Investigate Lexer, Object, and VM package failures as independent workstreams; do not mask implementation defects by weakening assertions.
- [ ] Recalculate Parser coverage and confirm 100% only after a completed CI artifact.

## Go CI #3045 evidence

- Commit tested: 1926759f930bd7e0a7883475c097c946ca3dc5a8.
- `gofmt` passed; `go test ./...` failed across lexer, object, parser, and vm packages.
- Coverage artifact `parser-coverage-reports` (artifact 17316497701): Lexer 690/690 statements = 100%; Parser 660/661 = 99.8487%. The sole uncovered range is `parser/parser.go:539.60,541.3`, the invalid structural-token-payload error return in `parseObject`.
- Race step failed, but `race-test.log` contained no `WARNING: DATA RACE` marker; no actual data race is established by this run.
- All three configured fuzz jobs and `go vet` passed.
- Diagnostic artifact `go-ci-diagnostics` (artifact 17316702198) contains complete `go-test.log`, `parser-coverage.log`, and `race-test.log`.

## Implementation

- `parser/parser_test.go`: added `TestParseObjectRejectsStructuralTokenPayload`; updated preflight cursor expectations for late malformed atom payloads and nested malformed atoms; repaired consistent coordinates in `FuzzParserConfiguredDepthBoundary`.
- Commit: f8295758099b0e54521a3b94080111a57573a4b9.
- No production Go code changed in this increment.

## Validation

- New Go CI #3047 (Run 50505795532) and Runner Diagnostic #2661 (Run 50505795549) were queued after the test changes; results pending.
- No local Go test command was run in this environment; only CI artifacts from #3045 were inspected.