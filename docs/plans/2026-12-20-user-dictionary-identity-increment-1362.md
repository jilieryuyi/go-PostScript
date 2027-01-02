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
| 1362.2 | Mutate userDictionaryIdentity in the registered operator that replaces core stacks | [x] Complete |
| 1362.3 | Assert identity pointer is restored after deferred integrity failure | [x] Complete |
| 1362.4 | Commit regression test in existing vm/vm_test.go | [x] Complete — f223b15 |
| 1362.5 | Inspect CI; run focused/full tests when runner is available | [x] VM package and VM Race passed in CI #50589152149; full run failed only in Parser package |

## Guardrails
- Work only on `main`.
- Keep VM tests grouped in `vm/vm_test.go`.
- Do not add redundant test files.
- CI queued means unverified, not passed.


## Progress update
- [x] Extended existing `TestExecuteDeferredIntegrityFailureRollsBackDictionaryEntries` in `vm/vm_test.go`.
- [x] The registered operator now deliberately sets `context.userDictionaryIdentity = nil` while replacing core stacks.
- [x] The test asserts the exact original identity pointer is restored after deferred integrity failure.
- [x] Test commit: `f223b15c32dd64466e9a4d96dd66c883be2d7a1e`.
- [x] CI run #50589152149 detected; pending at last check. Previous queued run #50588836728 was cancelled by newer push.
- [ ] Inspect runner output and validate focused/full test suites.


## Final validation
- CI #50589152149 reports `ok github.com/jilieryuyi/go-PostScript/vm` in both the normal suite and `go test -race ./...`.
- Full workflow remained red because of Parser test expectation failures addressed by Increment 1363; this VM regression is confirmed green in the same CI run.
