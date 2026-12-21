# Increment 1742 — shared endpoint Flush failure must not drain input

## Goal
Specify the failure boundary when a shared ReadWrite endpoint publishes output during Flush but reports an error: File.Flush must return the output error immediately and must not consume newly readable input.

## Tasks
- [x] Reuse sharedFlushAppendStream in object/object_test.go.
- [ ] Extend the helper to report a configurable Flush error after publishing staged bytes.
- [ ] Assert File.Flush returns that exact error, performs no input reads, preserves published bytes, and leaves the file open.
- [ ] Assert a later Read can still consume the published bytes and then observe EOF.
- [ ] Run formatting, focused/full tests, race, configured fuzz, Vet, coverage gates; monitor hosted CI and fix evidenced failures.

## Constraints
- Continue directly on main.
- Keep all related tests in object/object_test.go; no new test file.
- No production change unless the regression exposes a defect.

## Acceptance
An output Flush error short-circuits ReadWrite input draining; no readable bytes are lost, and the File remains usable.
