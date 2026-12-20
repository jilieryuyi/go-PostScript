# Increment 1327 — Latest-source CI priority

## Evidence
- Main HEAD before change: `9bff37ea79651f8af37ac3f72a48763da5684bb4`.
- Run #3484 / 50581814601 targeted the current HEAD and remained `pending` with zero jobs.
- Older run #3482 / 50581484114 still had test job `156075412999` queued.
- Both were under the v3 workflow-level concurrency policy. GitHub's documented default allows one running and one pending run per group; a new run replaces the pending run, but with `cancel-in-progress: false`, an older run can continue holding the group.

## Change
- Keep `go-postscript-ci-v3-${{ github.ref }}` as the group.
- Set `cancel-in-progress: true` so new main commits supersede stale queued/running CI and latest source is prioritized.

## Checklist
- [x] Confirm stale queue state from run/job APIs.
- [x] Verify intended semantics against GitHub Actions concurrency documentation.
- [x] Update concurrency policy.
- [ ] Confirm new latest-source run starts and receives a runner.
- [ ] Verify gofmt, `go test ./...`, race, fuzz, vet, and 100.0% Lexer/Parser statement coverage.
- [ ] If still queued, inspect runner access/labels and repository/org concurrency quota; stop rotating group names.

## Validation
Only workflow configuration and development records changed. No Go test or coverage pass is claimed.
