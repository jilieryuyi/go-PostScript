# Increment 372 — Dictionary shared nested Dictionary CopyFrom rounds

## Goal
Exercise repeated CopyFrom merges when multiple outer keys share one nested Dictionary, then delete and reinsert one outer key without disturbing the remaining aliases or source references.

## Checklist
- [x] Inspect existing nested-Dictionary identity, delete/reinsert, and repeated CopyFrom tests.
- [x] Add one grouped regression test to object/object_test.go; do not create a new test file.
- [x] Verify two source keys preserve one shared nested Dictionary identity in the destination.
- [x] Verify repeated CopyFrom preserves destination insertion order and nested identity.
- [x] Delete and reinsert one outer key with a replacement nested Dictionary.
- [x] Verify the remaining destination alias and source aliases still reference the original nested Dictionary.
- [x] Verify mutations through the remaining destination alias are visible through the source, while the replacement remains independent.
- [ ] Run gofmt, focused Dictionary tests, and go test ./...; execution remains unverified.
- [x] Go CI run 50378741523 and Runner Diagnostic run 50378741501 failed before executing steps; both job step lists are empty. Classified as runner infrastructure failure, non-blocking.

## Scope
Test-only increment. No production implementation changes. CI runner infrastructure failures are non-blocking; do not report unexecuted tests as passing.
