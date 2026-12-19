# Increment 987 — Keep main-branch CI runs from cancelling one another

- [x] Inspect `.github/workflows/ci.yml` after repeated Go CI runs were cancelled while a newer main commit arrived.
- [x] Confirm the workflow used `concurrency.cancel-in-progress: true`, which cancels an in-progress run in the same ref concurrency group.
- [x] Change `cancel-in-progress` to `false` so main-branch validation runs queue rather than cancelling earlier runs.
- [ ] Observe the workflow run triggered by this change and verify that test, coverage, race, fuzz, and Vet steps execute to completion.
- [ ] Review Runner Diagnostic queue behavior independently; do not assume its queued state is caused by the Go CI concurrency group.
- [ ] Continue Parser Resolver preflight performance review only after collecting a completed baseline; avoid unmeasured optimizations.
- [ ] Update this plan and development status/log with completed CI evidence.

## Rationale

Several Go CI runs for consecutive main commits were observed cancelled before the main `go test` step could produce a result. The workflow explicitly grouped runs by ref and set `cancel-in-progress: true`. This policy is counterproductive for the repository's incremental commit workflow: each new code push can cancel the previous validation before it reaches meaningful test coverage. Queueing runs preserves a complete validation result for each commit and prevents the latest test run from being perpetually pre-empted.

## Implementation

- Changed `.github/workflows/ci.yml`: `cancel-in-progress: true` → `false`.
- Commit: abca63535d6b37f8625815fd10a412a0c7eeb139.
- No production Go code or test files changed in this increment.

## Validation

- Before the change, Go CI #3038 (Run 50504582293) had entered `in_progress` but only showed the `Set up job` step; Runner Diagnostic #2652 (Run 50504582283) was queued.
- The workflow change itself will trigger a new Go CI run. Its result is pending; no test success is claimed.