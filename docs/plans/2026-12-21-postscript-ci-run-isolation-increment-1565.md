# Increment 1565 — CI run isolation

## Problem
Repeated main-branch pushes shared one workflow concurrency group and used cancel-in-progress=true, so later commits could cancel earlier validation runs.

## Change
- Include github.sha in the concurrency group, isolating every source revision.
- Set cancel-in-progress=false so an active validation is never cancelled by a newer push.
- Keep the existing test, coverage, race, fuzz, and vet stages unchanged.

## Acceptance
- [x] Update workflow concurrency configuration.
- [ ] Confirm a new run is created for the workflow-fix commit.
- [ ] Confirm formatting, tests, coverage, race, fuzz, and vet results from hosted CI.
