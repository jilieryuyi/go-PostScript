# Increment 1362 — Regression-test permanent dictionary identity rollback

Date: 2026-12-20
Branch: `main`
Related fix: `85e11477143338d79f4b0913bab56338313a1ce0`
Pending CI: #50588836728 / job #156098016433 (queued)

## Evidence
- `Interpreter.Execute` now snapshots and restores `ExecutionContext.userDictionaryIdentity`.
- Existing `TestExecuteDeferredIntegrityFailureRollsBackDictionaryEntries` verifies restoration of SystemDictionary and UserDictionary, but does not mutate/assert the private identity pointer.
- Therefore the production fix currently lacks a direct regression assertion.

## Plan

| Item | Work | Status |
|---|---|---|
| 1362.1 | Verify existing rollback test and production snapshot/restore path | [x] Complete |
| 1362.2 | Mutate userDictionaryIdentity in the registered operator that replaces core stacks | [ ] Pending |
| 1362.3 | Assert identity pointer is restored after deferred integrity failure | [ ] Pending |
| 1362.4 | Commit regression test in existing vm/vm_test.go | [ ] Pending |
| 1362.5 | Inspect CI; run focused/full tests when runner is available | [ ] Pending |

## Guardrails
- Work only on `main`.
- Keep VM tests grouped in `vm/vm_test.go`.
- Do not add redundant test files.
- CI queued means unverified, not passed.
