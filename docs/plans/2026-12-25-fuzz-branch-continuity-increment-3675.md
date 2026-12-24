# Increment 3675 — fuzz campaign branch continuity guard

Date: 2026-12-25
Target: `main`

## Change

- [x] Re-audit the Tier-1 fuzz runner's post-campaign invariants.
- [x] Verify that the checked-out branch remains exactly `main` after every campaign, in addition to checking the pinned HEAD SHA and clean working tree.
- [x] Abort before launching subsequent campaigns if the branch changes.
- [x] Preserve six-target preflight, sequential 30-second runs, single-worker execution, and reproducibility metadata.
- [ ] Run `sh -n fuzz-tier1.sh` on a Go-enabled checkout.
- [ ] Execute all six campaigns and retain actual output.
- [ ] Run `./coverage.sh` and address measured uncovered source blocks.

## Acceptance

Each campaign must leave the checkout on `main`, at the initially pinned commit, with no tracked or untracked changes. This increment makes no claim of runtime validation.

## Status

**BRANCH CONTINUITY GUARD IMPLEMENTED / EXECUTION EVIDENCE PENDING / 88%.** The latest user-reported ordinary Go test pass is recorded separately. CI ignored.
