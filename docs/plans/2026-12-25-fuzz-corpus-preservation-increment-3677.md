# Increment 3677 — preserve mutation-fuzz corpus discoveries

## Finding
The Tier-1 runner's post-campaign `git status --porcelain` guard treated Go's newly discovered fuzz corpus files as an invalid working-tree mutation. A successful campaign that found an interesting input would therefore stop the sequence before later targets ran.

## Change
- Keep the initial clean-`main` requirement.
- After each campaign, continue to require branch `main` and the exact pinned HEAD.
- Reject all tracked-file changes, including staged changes.
- Permit only newly created, untracked corpus files under `lexer/testdata/fuzz/` and `parser/testdata/fuzz/`.
- Print and preserve discovered corpus paths between campaigns and at successful completion.

## Acceptance
- [x] Update `fuzz-tier1.sh` to distinguish Go-generated corpus additions from source/worktree mutations.
- [x] Preserve corpus files rather than deleting or resetting them.
- [x] Keep all six target preflights and sequential 30-second campaigns.
- [ ] Run `sh -n fuzz-tier1.sh` on a Go-enabled checkout.
- [ ] Execute all six campaigns on one exact `main` revision and retain the output.
- [ ] Run `./coverage.sh` and use measured uncovered ranges to drive coverage work.

## Validation boundary
No local shell, fuzz, or coverage execution is claimed in this increment. User-reported `go test ./... -json -timeout=300s` success remains the ordinary-suite checkpoint only. CI is ignored.
