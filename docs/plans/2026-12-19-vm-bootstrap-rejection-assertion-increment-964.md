# VM bootstrap rejection assertion correction — Increment 964

## Evidence

- Go CI for Parser fixture commit `ed27044` fails in the VM package with many unrelated interpreter/operator regressions.
- The failing subtest `TestStandardOperatorRegistryCheckedConstructionAndBootstrapRejections/dictionary_stack_too_small` reports got `[]*object.Dictionary{}` and want `[]*object.Dictionary(nil)`.
- `ExecutionContext.InitializeDictionaries` checks `DictionaryStack.limit < 2` and returns before pushing either dictionary or setting metadata.
- The test snapshots the empty stack with `append([]*object.Dictionary(nil), values...)`, which converts a non-nil empty slice into nil. This makes the assertion fail despite no mutation.

## Scope

- Continue directly on `main`.
- Correct only the test snapshot in the existing `vm/vm_test.go` so it preserves nil-versus-empty slice identity while still detecting stack mutations.
- Do not change production behavior.
- Do not add test files; keep VM tests grouped in `vm/vm_test.go`.

## Checklist

- [x] Archive this plan before implementation.
- [x] Preserved the original empty-slice nilness in the bootstrap rejection test snapshot.
- [x] Updated plan, status, and development log incrementally.
- [ ] Observe fresh CI and separate this corrected assertion from the remaining VM failures.

## Implementation

- The initial patch `efc6446` matched an earlier identical expression and failed `gofmt`; corrected the target to the intended test function in `c3017af` (`test(vm): scope empty stack snapshot fix`).
- The snapshot now allocates a non-nil empty copy only when the original stack slice is non-nil, retaining nil/empty distinction while detecting appended entries.
- No production code changed and no new test file added.
- Fresh CI for the corrected target pending; the earlier formatting failure is superseded by `c3017af`.

## Acceptance

- A rejected initialization with insufficient dictionary-stack capacity leaves the dictionary stack observationally unchanged.
- The regression assertion distinguishes nil and non-nil empty slices correctly.
- No production code change and no new test file.
