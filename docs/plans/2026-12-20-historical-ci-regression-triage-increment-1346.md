# Increment 1346 — Historical CI regression triage and current-run gate

Date: 2026-12-20
Branch: main
Base HEAD: f1a27464fdaebd4772c6dea165057c9b1f30081c

## Findings
- The current source-validation run #3511 (run ID 50586257856, tested source SHA 99b76c0c28984ad7785d55076cdc74884296b3eb) remains pending; its single test job is queued and has no logs. Do not start a competing source push while this run is queued, because workflow concurrency cancels older runs.
- Historical run #3491 (run ID 50583410712, tested an earlier source revision) failed gofmt on vm/vm.go, parser tests, race tests, and go vet. Its parser diagnostics include source cursor/preflight behavior, BOS graph alias/cycle materialization, Resolver side-effect/error behavior, and opaque binary line-ending positions.
- The historical vet diagnostic was `vm/vm_test.go:8043:23: stack.At undefined (type *ExecutionStack has no field or method At)`. This is tied to the old run's source revision; current main's vm_test.go has since evolved, so it must be rechecked against a fresh run before changing API surface.
- The old gofmt diagnostic showed only field alignment in ExecutionContext. Current main's vm/vm.go still visibly contains misaligned struct fields and should be normalized after run #3511 begins/finishes, so it does not cancel the only queued current-source validation.
- Historical parser test output had 100.0% statement coverage despite test failures. Coverage percentage alone is not a passing test suite.
- Tests remain grouped by module (`parser/parser_test.go`, `vm/vm_test.go`); do not create one-file-per-case tests.

## Checklist
- [x] Inspect historical failed job logs and identify exact failing stages and representative diagnostics.
- [x] Separate old-revision failures from the current queued source revision.
- [x] Confirm current run #3511 remains pending/queued with no executable diagnostics.
- [x] Preserve the single in-flight validation run; do not push a competing source commit while it is queued.
- [ ] Inspect #3511 after runner starts and classify its actual result.
- [ ] Re-run current main CI after formatting-only cleanup and fix only failures reproduced on current source.
- [ ] Require go test ./..., 100% Lexer/Parser statement coverage, race, fuzz, and go vet success.

## Next step
Wait for #3511 to execute. Then normalize vm/vm.go with gofmt and validate the current source in a single follow-up commit; use the resulting logs to prioritize Parser/BOS or VM fixes rather than copying stale failures from #3491.
