# Increment 340 — Composite sharing and replacement lifetime

## Goal
Cover shared Array/Procedure payloads, multi-level composite nesting, and the lifetime of external composite values after a Dictionary entry is replaced or deleted.

## Findings
- Array and Procedure values store children in `Object.Children`; copying an Object copies the slice header and retains shared backing storage.
- Dictionary values may store a `*Dictionary` in `Object.Value`; copying the Object retains pointer identity.
- Replacing or deleting an Entry updates/removes only the dictionary's association. Previously returned Object values remain valid according to Go slice/pointer reachability.

## Checklist
- [x] Add a test where two entries share the same Array children backing storage.
- [x] Add a multi-level Procedure -> Array mutation test through an Entries snapshot.
- [x] Add replacement and deletion tests proving previously held composite values remain usable and isolated from the new association.
- [x] Keep tests in existing `object/object_test.go`; no new test file.
- [ ] Run gofmt, focused object tests, and `go test ./...`; runtime validation remains unverified.
- [x] Archive plan and update cumulative plan/status/log.

## Design boundary
No deep-copy, reference-counting, or ownership changes are introduced. The tests document current Go value/slice/pointer semantics for composite payloads.

## CI follow-up
- [x] CI diagnosis: Go CI run `50370420649` (job `155395540185`) and Runner Diagnostic run `50370420801` (job `155395540608`) failed with `steps: null` and `logs_url: null`; no Go test output was produced.
- [ ] gofmt, focused object tests, and `go test ./...` remain unexecuted; runtime validation is unverified. Runner startup failure is non-blocking.
