# Increment 1728 — Shared ReadWrite deferred EOF append and pushback

## Scope
Exercise the shared-endpoint recovery path when a Reader returns its final data and io.EOF together, then the caller pushes the byte back and appends new data through the identical Writer endpoint.

## Findings
- Existing shared-endpoint tests cover ordinary EOF followed by append and pushback ordering before append.
- The combined data-plus-EOF path stores a deferred EOF while exposing the final byte. The interaction between that state, UnreadByte, a shared write, and BytesAvailable deserves a direct regression.

## Changes
- Added a small shared Reader/Writer test endpoint in object/object_test.go that reports data and EOF together and exposes its immediately available length.
- Added a subtest to the existing shared endpoint state-transition test.
- Asserted pushback availability before append, combined pushback/appended availability after append, byte ordering (ab), and EOF/availability after the appended byte is consumed.
- No production change; no new test file.

## Acceptance
- [x] Add regression for data-plus-EOF followed by pushback and shared append.
- [x] Verify availability and byte ordering across the state transitions.
- [x] Keep tests grouped in object/object_test.go.
- [ ] Run gofmt and focused/full tests, race, configured fuzz, Vet, and coverage gates.
- [ ] Reconcile hosted CI and fix any failures.

## Status
Test enhancement committed to main; formatting, execution, and CI validation pending.
