# Increment 3673 — fuzz campaign working-tree integrity guard

Date: 2026-12-25
Target: `main`

## Change

- [x] Re-audit all six Tier-1 fuzz target names against the actual Lexer and Parser test declarations.
- [x] Strengthen `fuzz-tier1.sh`: after every campaign, verify both that HEAD remains the initially recorded commit and that the working tree remains clean.
- [x] Abort immediately if a campaign changes tracked or untracked checkout state, preventing subsequent targets from running against a modified tree.
- [x] Preserve sequential execution, one worker, 30-second per-target windows, and UTC/environment metadata.
- [ ] Run `sh -n fuzz-tier1.sh` on a checkout.
- [ ] Execute all six campaigns on a clean `main` checkout and retain their output.
- [ ] Execute `./coverage.sh` and use measured uncovered ranges for focused tests.

## Acceptance

The six campaign declarations exist, and the runner refuses to continue if either the tested commit or checkout cleanliness changes during the sequence. Actual fuzz and coverage execution evidence remains mandatory; no execution is claimed by this documentation-only increment.

## Status

**RUNNER INTEGRITY GUARD IMPLEMENTED / SHELL AND CAMPAIGN EXECUTION PENDING / 80%.** The user's latest full-suite pass is accepted separately and does not substitute for fuzz or coverage evidence. CI ignored.
