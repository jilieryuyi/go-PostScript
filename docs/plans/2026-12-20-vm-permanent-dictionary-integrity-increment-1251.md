# Increment 1251 — VM permanent dictionary-stack integrity

Date: 2026-12-20
Branch: `main`

## Evidence
- `Execute` captures the dictionary-stack object identity and validates entries before execution.
- Callback-boundary checks verify the dictionary-stack pointer and the context's SystemDictionary/UserDictionary fields, but do not revalidate the permanent base entries after a callback.
- The exported `DictionaryStack.Pop` API can be called by a registered extension callback. A callback can therefore remove a permanent base dictionary while returning nil; the current callback boundary does not immediately reject this mutation.
- Ordinary temporary scope changes through begin/end must remain permitted. Only the permanent base and entry validity are invariants.

## Tasks
- [x] Archive the plan before source/test changes.
- [x] Revalidate dictionary-stack entries and permanent base metadata after every operator callback.
- [x] Reject callback damage to the permanent dictionary base; Execute failure cleanup restores the entry snapshot without rejecting valid temporary scopes.
- [x] Add grouped tests in `vm/vm_test.go` for removal/replacement of permanent base entries, nil entries, recovery, interpreter reuse, and valid temporary scope push/pop.
- [ ] Run gofmt, focused VM tests, full tests, race, and vet where execution is available.
- [x] Inspect Actions and commit status: no workflow run and no combined status checks are visible for test commit `ccf32de981ff289f7a1eb52a0d747d90c296d7e0`.
- [x] Incrementally update development plan, status, and this archive.

## Validation
- Source commit: `b42c901ef5501d7c8c0d58dd22aab3ec61b248dd` (`fix(vm): validate permanent dictionaries after callbacks`).
- Regression test commit: `ccf32de981ff289f7a1eb52a0d747d90c296d7e0` (`test(vm): cover permanent dictionary callback integrity`).
- No workflow run or combined status checks are visible for the final test commit.
- Local gofmt, focused VM tests, full tests, race, fuzz, and vet remain unverified; no pass is claimed.
