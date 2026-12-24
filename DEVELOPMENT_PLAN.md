

## Increment 3677 — preserve fuzz corpus discoveries
- [x] Fix the Tier-1 runner so newly generated Go fuzz corpus files do not prematurely abort the remaining campaigns.
- [x] Continue rejecting tracked/staged file changes and any branch or HEAD change.
- [x] Allow and print only untracked files under `lexer/testdata/fuzz/` and `parser/testdata/fuzz/`; preserve them for regression use.
- [ ] Validate shell syntax and execute all six campaigns on one exact `main` revision.
- [ ] Run `./coverage.sh` and use actual uncovered ranges to drive focused tests in existing package test files.
- Plan archive: `docs/plans/2026-12-25-fuzz-corpus-preservation-increment-3677.md`.
- **Status: FUZZ CORPUS GUARD CORRECTED / CAMPAIGN AND COVERAGE EXECUTION PENDING.** CI ignored.
