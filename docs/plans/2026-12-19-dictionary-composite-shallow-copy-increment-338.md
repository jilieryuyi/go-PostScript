# Increment 338 — Dictionary composite shallow-copy semantics

## Goal
Make the boundary between detached entry slices and shared composite Object payloads explicit without accidentally deep-cloning PostScript composite values.

## Findings
- `Entries()` copies the outer `[]Entry`, not nested `Object.Children` slices.
- `CopyFrom()` uses `Entries()` and therefore retains the same shallow composite payload sharing.
- Deep-copying all children would change sharing/identity behavior and is not introduced without a complete object-reference model.

## Checklist
- [x] Audit Object representation and Dictionary Entries/CopyFrom copy behavior.
- [x] Clarify Entries API comment: detached entry slice, shallow Object payloads.
- [x] Test that replacing snapshot entries is isolated while nested composite Children remain shared.
- [x] Test that CopyFrom preserves composite payload sharing in both directions.
- [x] Keep tests in existing `object/object_test.go`; no new test file.
- [ ] Run gofmt, focused object tests, and `go test ./...`; runtime validation remains unverified.
- [x] Archive plan and update cumulative plan/status/log.

## Design note
Treat the Entry slice as a detached container snapshot. Treat nested composite payloads as shallowly copied shared data in the current representation. Revisit deep-copy behavior only alongside explicit PostScript composite reference semantics.

## CI follow-up
- [x] CI diagnosis: Go CI run `50369911430` (job `155393791232`) and Runner Diagnostic run `50369911434` (job `155393790259`) failed with `steps: null` and `logs_url: null`; no Go test output was produced.
- [ ] gofmt, focused object tests, and `go test ./...` remain unexecuted; runtime validation is unverified. Runner startup failure is non-blocking.
