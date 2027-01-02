# Increment 1219 — CI runner queue and historical failure classification

Date: 2026-12-20
Branch: main
Base HEAD: 45d68bfb21e498d640f1e3cc0cc28156bd750093

## Goal
Determine whether the long-running canonical CI queue is a runner-allocation problem or a source failure, and classify available auxiliary-runner evidence without applying stale fixes to current source.

## Findings
- Canonical Go CI #3324 (run 50554185673) is still pending; its only job 155990900841 is queued with no steps. The run's last update remains 2026-12-19T23:32:10Z.
- The repository's opt-in Runner Diagnostic workflow has historical queued runs from commits before its current workflow_dispatch-only configuration. These old runs do not establish a current-main source failure.
- An ubuntu-slim diagnostic run successfully allocated a runner, checked out source, installed Go, and reached the complete test suite. A different earlier diagnostic run failed compilation in parser/lexer tests and exposed numerous Object behavior failures; its source SHA is 72c8486187bcfb2f553dbe0155056ee43deb9b6f, not current main.
- The old diagnostics include Parser test syntax and Lexer test struct-literal compile errors plus Object behavior assertions. These are historical findings only; source/test files have since changed. No stale failure was copied into current code.
- Current CI queue status is unresolved infrastructure scheduling, while historical auxiliary-runner test failures are separate evidence.
- Module test files remain grouped: lexer/lexer_test.go, parser/parser_test.go, object/dictionary_test.go and object/object_test.go, vm/vm_test.go.

## Checklist
- [x] Poll canonical Go CI #3324 and inspect its job state.
- [x] Inspect recent Runner Diagnostic workflow history.
- [x] Confirm an ubuntu-slim run successfully allocated a runner and reached Go tests.
- [x] Inspect historical failure logs and record their source SHA.
- [x] Classify historical compile/Object failures as stale, not current-main defects.
- [x] Preserve module-level test grouping; no new test files.
- [x] Archive this increment and update progress documents.
- [ ] Obtain current-main canonical CI runner execution and logs.
- [ ] Run full tests, gofmt, 100.0% Lexer/Parser coverage, race, fuzz, and vet on current source.
- [ ] Fix only failures reproduced on current main.

## Decision
No source changes are justified from historical logs because the failing run used an older source SHA. The canonical current-source job has not started, so current validation remains pending. The auxiliary workflow is now opt-in; do not re-enable push-triggered duplicate validation while the hosted runner queue is congested.

## Next increment
Increment 1220: continue bounded static review of Parser public API invariants and monitor #3324. Once a current-source job runs, use its logs as the remediation baseline.
