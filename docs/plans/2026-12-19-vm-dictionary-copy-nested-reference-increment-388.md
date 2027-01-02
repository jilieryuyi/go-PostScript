# Increment 388 — VM dictionary copy 与嵌套字典引用语义

## Goal
Verify that VM dictionary `copy` copies key/value bindings while preserving nested Dictionary object references (shallow copy), and that subsequent nested mutation is visible through both copied bindings without coupling later outer-binding replacement.

## Audit
- `operatorCopy` delegates dictionary copying to `Dictionary.CopyFrom`.
- `CopyFrom` snapshots and replaces top-level entries but stores Object values as-is; nested dictionary payload pointers therefore remain shared.
- Existing coverage exercises top-level alias replacement, capacity failure atomicity, and EncodedName key normalization. A direct nested-reference integration regression was missing.

## Scope
- Add one test to existing `vm/vm_test.go`; no new test file.
- Seed source and destination with the same outer key pointing to different nested dictionaries, plus a second source alias key and destination-only entry.
- Execute VM dictionary `copy`; verify source nested pointer replaces destination's prior binding, destination-only entry survives, and both copied keys retain the same nested pointer.
- Mutate the nested dictionary through a `get` from destination followed by `put`; verify the mutation is observable through source and destination references.
- Replace the source outer binding after copy; verify destination's outer binding remains unchanged.
- No production changes unless a regression is exposed.

## Checklist
- [x] Inspect latest main, operatorCopy, Dictionary.CopyFrom, and existing dictionary copy tests.
- [x] Add nested-reference shallow-copy integration test to existing vm/vm_test.go.
- [x] Verify overwritten outer binding, destination-only retention, and shared nested pointer identity.
- [x] Verify nested mutation visibility through both source and destination bindings.
- [x] Verify post-copy outer binding replacement remains independent.
- [x] Keep test in existing module test file; no production changes and no new test files.
- [ ] Run gofmt, focused VM tests, and go test ./...; connector does not provide execution, so validation remains unverified.
- [x] Update cumulative plan, status, log, and standalone increment archive.
- [ ] Inspect push CI; infrastructure failures remain non-blocking.

## Validation targets
- Destination retains its destination-only entry while source keys replace matching destination bindings.
- Copied nested dictionary values are pointer-identical to source nested dictionary.
- Nested mutation is visible through both top-level dictionaries.
- Rebinding a top-level key in source does not change destination's top-level binding.
