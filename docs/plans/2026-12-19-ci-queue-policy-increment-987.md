# Increment 987 — Keep main-branch CI runs from cancelling one another

- [x] Inspect `.github/workflows/ci.yml` after repeated Go CI runs were cancelled while a newer main commit arrived.
- [x] Confirm the workflow used `concurrency.cancel-in-progress: true`, which cancels an in-progress run in the same ref concurrency group.
- [x] Change `cancel-in-progress` to `false` so main-branch validation runs queue rather than cancelling earlier runs.
- [ ] Observe Go CI #3039 (Run 50504714337) triggered by the workflow change; it is queued and has not started.
- [x] Inspect the preceding Go CI #3038 (Run 50504582293): formatting passed; main `go test` failed; Parser coverage collection produced only a 10-byte `mode: set` profile; 100% coverage enforcement failed; race detector failed; all three fuzz jobs and `go vet` passed.
- [x] Request a rerun of the failed Go CI #3038 test job; GitHub accepted it and the new attempt is queued.
- [ ] Review Runner Diagnostic queue behavior independently; do not assume its queued state is caused by the Go CI concurrency group.
- [ ] Continue Parser Resolver preflight performance review only after collecting a completed baseline; avoid unmeasured optimizations.
- [x] Update this plan and development status/log with the available CI evidence; keep exact test failure and race causes open because job logs are unavailable.

## Rationale

Several Go CI runs for consecutive main commits were observed cancelled before the main `go test` step could produce a result. The workflow explicitly grouped runs by ref and set `cancel-in-progress: true`. This policy is counterproductive for the repository's incremental commit workflow: each new code push can cancel the previous validation before it reaches meaningful test coverage. Queueing runs preserves a complete validation result for each commit and prevents the latest test run from being perpetually pre-empted.

## Implementation

- Changed `.github/workflows/ci.yml`: `cancel-in-progress: true` → `false`.
- Commit: abca63535d6b37f8625815fd10a412a0c7eeb139.
- No production Go code or test files changed in this increment.

## Validation

- Before the change, Go CI #3038 (Run 50504582293) had entered `in_progress` but only showed the `Set up job` step; Runner Diagnostic #2652 (Run 50504582283) was queued.
- The workflow change itself will trigger a new Go CI run. Its result is pending; no test success is claimed.
## Follow-up evidence from Go CI #3038

- Run 50504582293 on commit 8d144f5: gofmt passed; `go test ./...` failed; parser coverage profile contained only `mode: set`, indicating the parser coverage command did not produce statement records; coverage enforcement failed; race detector failed. The three fuzz steps and `go vet` passed.
- Downloaded the artifact and inspected `parser.cover`; it is exactly 10 bytes (`mode: set`). `lexer.cover` contained normal statement records.
- GitHub's job-log endpoint returned BlobNotFound for the completed job, so the actual `go test` failure and race failure messages remain unknown. A rerun of the test job was accepted and is queued.
- Go CI #3039 (Run 50504714337) from the concurrency policy change is queued. Runner Diagnostic #2653 (Run 50504714339) is also queued.