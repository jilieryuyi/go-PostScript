# Increment 2783 — nested executable-array error recovery audit

## Goal

Audit partial progress and recovery semantics when a nested executable array encounters a runtime language error, such as an undefined executable name or a failing operator.

## Scope

- Trace the distinction between expansion-time failures (NoAccess, capacity overflow, malformed payload) and runtime failures after some children have executed.
- Verify already completed operand effects remain inspectable according to the VM's non-transactional ordinary-error semantics.
- Verify pending nested siblings and outer trailing objects are cleared and not replayed on interpreter reuse.
- Compare operator failure behavior with undefined-name failure behavior.
- Reuse existing tests in `vm/vm_test.go`; add coverage only for a concrete gap.
- Avoid production changes unless a reproducible defect is established.

## Checklist

- [x] Inspected Execute's ordinary-error and operator-error cleanup paths; ordinary language/operator errors preserve live operand effects, while deferred cleanup clears pending execution work and restores context attachment/guard.
- [x] Inventoried nested-array NoAccess, overflow, budget exhaustion, ordinary error, and operator-error coverage; no dedicated nested executable-array runtime-error regression existed.
- [x] Identified the missing nested runtime-error assertion for both undefined-name and operator-error paths.
- [x] Added `TestExecuteNestedExecutableArrayRuntimeErrorsPreserveProgressAndAllowReuse` to existing `vm/vm_test.go`, with undefined-name and operator-error subtests; verifies completed operands, cleared pending work/backing slots, restored guard/context, and no replay after interpreter reuse.
- [x] Updated `DEVELOPMENT_PLAN.md` and this archive.
- [ ] Await user-reported full `go test ./... -count=1 -v -timeout 300s` after this new regression; do not rerun the already reported earlier successful suite.
- [ ] Ignore CI results.

## Constraints

- Commit directly to `main`.
- No new test file.
- No speculative production changes.

## Status

Regression committed; awaiting user test feedback. Approximately 85% complete.

- Test commit: `7fa553015a58d9b9373a10c4239831902469ae4c`.
