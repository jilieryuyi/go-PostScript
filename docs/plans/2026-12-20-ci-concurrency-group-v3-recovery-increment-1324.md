# Increment 1324 — CI concurrency group v3 recovery

## Evidence before change
- main HEAD: `4d082613ba7b9a9240346207a5e3bd1f939abc17`.
- Run #3481 / 50581136614: created 2026-12-20T04:31:03Z; pending; zero jobs; last updated 04:31:04Z.
- Run #3479 / 50580739645: created 2026-12-20T04:26:18Z; queued; test job 156073111758 queued.
- Both runs use concurrency group `go-postscript-ci-v2-${{ github.ref }}`.

## Change
- Change the workflow concurrency group version to `go-postscript-ci-v3-${{ github.ref }}` so a new main push can use an independent group.
- Existing runs are not cancelled. This is a bounded recovery attempt, not a claim that the root cause is confirmed.

## Checklist
- [x] Capture exact state of the two blocked runs.
- [x] Update concurrency group version to v3.
- [ ] Confirm a fresh run is created for the resulting commit.
- [ ] Confirm it receives a runner/job and inspect logs.
- [ ] Verify formatting, full tests, race, fuzz, vet, and Lexer/Parser 100.0% statement coverage.
- [ ] If still blocked, inspect repo/org Actions concurrency and usage settings and pursue GitHub-side diagnosis.

## Validation
Only the workflow configuration and development records are changed. No Go test, race, fuzz, vet, or coverage result is claimed.
