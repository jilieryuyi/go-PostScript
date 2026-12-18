# Independent Lexer and Parser coverage gate — increment 113 — 2026-12-18

Branch: main
Baseline: 758de18ed0b891f7e679233b5a2763129557ced6

| ID | Work item | Status | Acceptance |
| --- | --- | --- | --- |
| C113-01 | Add one reproducible coverage entry point | Completed | Root coverage.sh uses only Go toolchain and POSIX shell; no third-party dependency |
| C113-02 | Run full repository tests before package coverage | Implemented, execution pending | Script invokes go test ./... first |
| C113-03 | Generate independent Lexer and Parser coverage profiles | Implemented, execution pending | Profiles generated in a temporary directory and cleaned on exit |
| C113-04 | Enforce 100.0% statement coverage independently | Implemented, execution pending | Script exits nonzero if either package total is below 100.0% |
| C113-05 | Execute the script and record actual totals | Pending | Requires a functioning Go execution environment; never infer success from CI status alone |

## Design notes

- Keep the workflow dependency-free: `go test`, `go tool cover`, POSIX `sh`, `awk`, and `mktemp` only.
- Avoid adding generated coverage artifacts to the repository.
- A failure below 100.0% is an actionable coverage gap, not a reason to stop unrelated development.
- This script measures package-level statement coverage independently; it does not claim that 100.0% has already been achieved.

## Verification boundary

The current tool session cannot resolve github.com from the container, and the GitHub Actions runner jobs have not exposed steps/logs. Script execution remains pending until a usable Go runner is available.
