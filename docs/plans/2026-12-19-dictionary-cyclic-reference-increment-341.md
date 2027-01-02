# Increment 341 — Cyclic references and cross-kind nesting

## Goal
Document the current object graph semantics when Dictionary values reference other dictionaries cyclically, including cycles copied through Dictionary.CopyFrom and Dictionary pointers nested in Array/Procedure children.

## Checklist
- [x] Verify two dictionaries can hold mutual references through DictionaryKind Object.Value.
- [x] Verify identity and mutation visibility when traversing a mutual-reference cycle.
- [x] Verify CopyFrom preserves referenced dictionary pointers and the copied graph's links to the original source.
- [x] Verify Array -> Dictionary and Procedure -> Array -> Dictionary nesting retains pointer identity.
- [x] Break explicit cycle edges in tests after assertions; no production ownership or GC behavior is assumed.
- [x] Keep all tests in existing `object/object_test.go`; no new test file.
- [ ] Run gofmt, focused object tests, and `go test ./...`; runtime validation remains unverified.

## Design boundary
These tests document ordinary Go pointer reachability and shallow Object copies. They do not imply cycle collection, reference counting, deep-copy semantics, or a new object-reference abstraction.

## CI follow-up
- [x] CI diagnosis: Go CI run `50370693905` (job `155396495867`) and Runner Diagnostic run `50370693776` (job `155396494700`) failed with `steps: null` and `logs_url: null`; no Go test output was produced.
- [ ] gofmt, focused object tests, and `go test ./...` remain unexecuted; runtime validation is unverified. Runner startup failure is non-blocking.
