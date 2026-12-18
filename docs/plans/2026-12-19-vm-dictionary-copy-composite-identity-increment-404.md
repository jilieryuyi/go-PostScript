# Increment 404 — VM Dictionary copy 复合值引用身份覆盖

## Goal
Extend dictionary-copy shallow-copy guarantees beyond nested dictionaries to other composite payloads stored as dictionary values.

## Audit findings
- Existing VM coverage already includes dictionary self-copy permission matrix, nested-dictionary identity, destination-only entry retention, key alias merging, capacity atomicity, malformed operands, and full source/destination access matrix.
- Repeating those cases would add noise without new coverage.
- `Dictionary.Entries` snapshots entries shallowly; `CopyFrom` assigns Object values, preserving pointer-backed Array/String payloads and Procedure Children slice headers.

## Scope
- Add one focused test in existing `vm/vm_test.go` with nested Array, String, and Procedure values.
- Assert copied values retain the exact Array and String pointers and the Procedure Children backing storage.
- Mutate the nested Array/String after copy and verify the mutations are visible through source and destination bindings.
- Keep production code unchanged unless the test exposes a defect; do not add a new test file.

## Checklist
- [x] Inspect existing dictionary copy coverage and avoid duplicate self-copy/permission/capacity cases.
- [x] Add one focused test covering nested Array, String, and Procedure payload identity plus shared Array/String mutation visibility.
- [x] Update plan, status, and development log.
- [ ] Run gofmt, focused VM tests, and `go test ./...`; record actual execution.
- [x] Inspect push CI: Go CI run 50387203557 and Runner Diagnostic run 50387203512 failed with `steps=null`; no validation steps ran. Classified as recurring CI/Runner infrastructure failure.
