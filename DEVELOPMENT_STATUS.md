

## Increment 3677 — fuzz corpus preservation guard
- [x] Accepted the user's latest `go test ./... -json -timeout=300s` pass as the ordinary-suite checkpoint; no redundant run performed.
- [x] Found that the post-campaign clean-tree guard rejected Go-generated untracked fuzz corpus files, preventing later targets from running after an interesting input was discovered.
- [x] Updated `fuzz-tier1.sh` to retain branch and pinned-HEAD checks, reject tracked/staged changes, and allow only new corpus files beneath `lexer/testdata/fuzz/` or `parser/testdata/fuzz/`.
- [x] The runner prints discovered corpus paths and preserves them; no cleanup/reset is performed.
- [x] Added plan: `docs/plans/2026-12-25-fuzz-corpus-preservation-increment-3677.md`.
- [ ] Run `sh -n fuzz-tier1.sh` and execute all six 30-second mutation campaigns on a Go-enabled clean `main` checkout.
- [ ] Run `./coverage.sh` and use measured function/source-block diagnostics for targeted tests.
- **Status: RUNNER GUARD FIXED / USER-REPORTED FULL SUITE PASS / FUZZ AND COVERAGE EXECUTION PENDING.** No local shell, fuzz, or coverage execution is claimed. CI ignored.
