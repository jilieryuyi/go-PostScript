# Increment 3674 — Tier-1 fuzz target preflight

Date: 2026-12-25
Target: `main`

## Change

- [x] Add a discovery preflight for all six Tier-1 fuzz targets using `go test -list`.
- [x] Verify exact target names in their expected packages before starting any 30-second fuzz campaign.
- [x] Fail early with the missing target and package if discovery fails, rather than spending time on earlier campaigns first.
- [x] Preserve the existing clean-main requirement, fixed revision metadata, sequential execution, one worker, post-campaign HEAD and working-tree checks.
- [ ] Run `sh -n fuzz-tier1.sh` on a Go-enabled checkout.
- [ ] Execute the six campaigns and retain actual output.
- [ ] Run `./coverage.sh` and address measured uncovered source blocks.

## Acceptance

All six targets must be discovered before the first mutation campaign begins; each campaign must continue to pass the existing immutable-revision and clean-working-tree checks. No runtime validation is claimed by this change.

## Status

**TARGET PREFLIGHT IMPLEMENTED / EXECUTION EVIDENCE PENDING / 85%.** The user-reported ordinary test suite remains a separate checkpoint. CI ignored.
