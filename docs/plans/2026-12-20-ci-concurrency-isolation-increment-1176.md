# Increment 1176 — isolate Go CI from stale concurrency group

## Scope
Attempt a narrowly scoped recovery for the long-pending Go CI run with zero jobs. The workflow previously placed all main-branch Go CI runs in one concurrency group. Preserve all validation commands and quality gates; change only the concurrency group identifier so the next workflow run is not serialized behind the stale group.

## Completed
- [x] Archived this plan before implementation.
- [x] Changed only the Go CI concurrency group name from `go-postscript-ci-${{ github.ref }}` to `go-postscript-ci-v2-${{ github.ref }}`.
- [x] Verified the workflow diff changes only the group identifier; test, race, fuzz, vet, artifact, and coverage commands remain unchanged.
- [x] Confirmed the workflow-file push generated Go CI run `50546517568` for commit `40e489e8bf5492648f78b8ed7a5dfb1199709846`.
- [x] Confirmed the new run created Job `test` (job ID `155965810905`); unlike the old run, the new run is no longer a zero-job Pending record.
- [x] Rechecked the new run: overall status `queued`; its single job is also `queued`, with no logs, started steps, or artifacts.
- [x] Preserved the 100.0% Lexer and Parser statement coverage gates and all validation steps.

## Not done / blockers
- [ ] Wait for GitHub-hosted runner allocation; no step output is available yet.
- [ ] Once the runner starts, inspect formatting, full tests, both package coverage profiles, race, all three fuzz targets, vet, logs, and artifacts.
- [ ] If the new job remains queued, the concurrency-group hypothesis is not confirmed as sufficient; continue treating this as a runner allocation/service issue and do not keep changing group names.
- [ ] Resume source/test development from real failures or uncovered statements; verify both 100.0% coverage gates.

## Status
The isolation change successfully created a fresh workflow run and a real queued job. It has not yet produced runner execution or validation results. The old run `50545815023` remains Pending with zero jobs; the new run `50546517568` has one queued job. No tests are claimed as passing.
