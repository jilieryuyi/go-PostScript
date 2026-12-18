# Increment 342 — Self-cycles and cyclic CopyFrom atomicity

## Goal
Extend cyclic object-graph coverage to direct self-reference, a three-node indirect cycle, capacity failure while copying a cyclic source, and multiple outer dictionaries sharing a cyclic graph through replacement/deletion.

## Checklist
- [x] Test a Dictionary that stores a pointer to itself and verify identity and mutation visibility.
- [x] Test a three-dictionary indirect cycle and traversal back to the original node.
- [x] Test CopyFrom capacity failure against a cyclic source and verify destination/source state remains unchanged.
- [x] Test two outer dictionaries sharing one cyclic graph; replace/delete outer associations and verify the graph remains usable.
- [x] Explicitly break cycle edges after assertions.
- [x] Keep tests in existing `object/object_test.go`; no new test file or production behavior change.
- [ ] Run gofmt, focused object tests, and `go test ./...`; runtime validation remains unverified.

## Design boundary
The tests document pointer identity and the existing transactional capacity check in CopyFrom. They do not add cycle detection, cycle collection, or deep-copy behavior.

## CI follow-up
- [x] CI diagnosis: Go CI run `50370950263` (job `155397392411`) and Runner Diagnostic run `50370950377` (job `155397392734`) failed with `steps: null` and `logs_url: null`; no Go test output was produced.
- [ ] gofmt, focused object tests, and `go test ./...` remain unexecuted; runtime validation is unverified. Runner startup failure is non-blocking.
