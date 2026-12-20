# Increment 1278 — VM context stack integrity error priority

Date: 2026-12-20
Branch: `main`

## Evidence
- CI #3421 Race log shows `TestExecuteRejectsReentryAfterBothRuntimeStacksAreReplaced` and `TestExecuteRestoresReplacedContextStackIdentities/dictionary_stack` receive a permanent-dictionary-stack error when the expected primary failure is a replaced execution-context stack.
- In `executeOperator`, `permanentDictionaryDepth()` is evaluated before `contextStackChanged` is returned. If the callback replaces `context.DictionaryStack`, the secondary validation error masks the primary stack-identity violation.
- Reordering the checks preserves permanent dictionary validation when the stack identity is unchanged, while making protected stack replacement the primary integrity error.

## Tasks
- [x] Archive plan before source changes.
- [x] Move context-stack identity failure ahead of dictionary-stack and permanent-dictionary validation errors.
- [ ] Keep dictionary-entry and permanent metadata validation for unchanged stack identities.
- [ ] Add/adjust regression coverage in existing `vm/vm_test.go` only if required.
- [ ] Validate focused and full VM suites through CI, including Race.


## Implementation
- Runtime commit: `8d0db1bb9d1b277d9fdc8e3a088b7470e00e3c89`.
- `executeOperator` now reports a replaced context stack before secondary dictionary-stack/permanent-metadata validation errors. Dictionary and permanent metadata checks remain active when stack identities are unchanged.
- No new test file added. CI validation pending.
