# Increment 2181 — CR pushback failure report / worktree synchronization

## Diagnosis
The three representative failures supplied for this increment contradict the files currently committed on remote `main`.

Verified remote `main`:
- `vm/vm_test.go` uses `readstring` (not `readhexstring`) to inspect the trailing space after the hex payload.
- The readstring/readhexstring lifecycle assertion expects the caller-owned file to remain open after their EOF read.
- `TestReadLineBareCRPushbackIsConsumedByToken` expects an executable `object.NameKind` for the unescaped name `next`.
- `TestTokenAndReadLineOperatorsShareCRPushback` contains the atomic fixture `x\\rZ\\n`.

These exact changes were committed in `edfefea0cfb60abf35d2b8cff32fa13cc5b94038` and remain present in current main. The current main HEAD is `c56cd4fc7abe6ded7677890ac1ee34c8cdb6a2a8`.

## Decision
Do not change production code or weaken/copy test assertions based on a stale failure transcript. The supplied local test run is not using the same `vm/vm_test.go` revision as remote main (or is executing another checkout/branch). First synchronize the exact worktree to current main, then rerun the focused tests and full suite. If failures persist on that exact revision, capture the new failure output and investigate the runtime path.

## Progress
- [x] Fetch current remote main test, operator, plan, status, and log files.
- [x] Verify all three representative test corrections are present in remote main.
- [x] Verify the Token/ReadLine combined fixture is `x\\rZ\\n`.
- [x] Record current remote main HEAD.
- [ ] Synchronize the failing local worktree to current main.
- [ ] Run focused CR pushback tests.
- [ ] Run `go test ./... -count=1 -v -timeout 10s` on that exact revision; ignore CI results as requested.

Status: diagnosis complete; no source change is warranted until the stale-worktree discrepancy is removed.
