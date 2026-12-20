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
- [ ] Revalidate dictionary-stack entries and permanent base metadata after every operator callback.
- [ ] Reject and restore callback damage to the permanent dictionary base without rejecting valid temporary scopes.
- [ ] Add grouped tests in `vm/vm_test.go` for removal/replacement of permanent base entries and valid temporary begin/end behavior.
- [ ] Run gofmt, focused VM tests, full tests, race, and vet where execution is available.
- [ ] Inspect Actions and commit status; distinguish no-run from executed tests.
- [ ] Incrementally update development plan, status, and this archive.

## Validation
- No local test execution result is assumed at planning time.
