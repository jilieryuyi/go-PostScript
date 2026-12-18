# Increment 334 — Dictionary key equality relation and type isolation

## Goal
Audit the dictionary key comparator as an equivalence relation and lock down cross-kind identity boundaries without introducing a new test file.

## Audit
- `equalDictionaryKey` first compares resolved name identity, then exact integer/real mathematical equality, then same-kind scalar equality.
- `validateDictionaryKey` excludes null, NaN, malformed payloads, unsupported composites, and unresolved encoded names from the valid key domain.
- Existing tests cover many individual aliases and numeric boundaries; a compact relation-level matrix is missing.

## Scope
- Extend only `object/object_test.go`.
- Use valid integer, real, boolean, string, name, and resolved encoded-name keys.
- Assert reflexivity and pairwise symmetry.
- Assert transitivity across all triples in the representative key set.
- Assert integer/boolean, integer/string, and case-distinct names remain separate.
- No production change unless the new regression test exposes a defect.

## Checklist
- [x] Audit `equalDictionaryKey`, `dictionaryName`, and key validation boundaries.
- [x] Add relation-level coverage to existing `object/object_test.go`; no new test file.
- [x] Include signed zero, integer/real aliases, all supported name representations, and cross-type non-collisions.
- [ ] Run gofmt, focused object tests, and `go test ./...`; not executed, validation remains unverified.
- [x] Archive plan, status, and development log on `main`.

## Validation status
The test is committed, but no Go command has been executed in this environment. Do not infer runtime success from source inspection or CI startup status.
