

## Corpus-preserving runner guard — Increment 3677
The runner requires a clean checkout before the sequence begins. Between campaigns, it permits only newly generated untracked corpus files under `lexer/testdata/fuzz/` or `parser/testdata/fuzz/`; these files are printed and preserved so Go's discovery of an interesting input does not prevent the remaining targets from running. Tracked/staged changes, unexpected untracked files, branch changes, and HEAD changes still abort the sequence. The six campaign results remain pending until the runner is executed and its output is recorded.
