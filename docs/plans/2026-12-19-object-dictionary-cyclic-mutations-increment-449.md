# Increment 449 — Cyclic references across replace, delete, repeated copy, and capacity failure

## Goal
Lock down mutation and failure semantics around cyclic Dictionary values: replacing/deleting an edge changes only that dictionary's membership/value slot; repeated CopyFrom calls preserve shallow pointer identity; capacity failure is atomic even when copied values form cycles.

## Scope
- Add one grouped test to object/object_test.go adjacent to the existing cyclic CopyFrom test.
- Replace a self-reference entry with a peer reference, then delete the edge and verify the source/peer graph is otherwise unchanged.
- Copy the same cyclic source into two destinations and copy it again into one destination; verify each destination has its own entry collection but retains references to the original source graph.
- Force CopyFrom capacity failure and assert destination entry count, order, keys, values, and original self-reference remain unchanged.
- No production changes unless a concrete defect is demonstrated; no new test files.

## Checklist
- [x] Inspect CopyFrom candidate-building and capacity validation: mutation occurs only after the complete candidate fits.
- [x] Inspect existing cycle test to keep related coverage together.
- [x] Archive this incremental plan.
- [x] Add grouped replace/delete/repeated-copy/atomicity coverage.
- [ ] Run gofmt, focused object tests, and go test ./...; record actual outcomes.
- [ ] Inspect push Go CI and Runner Diagnostic; CI failure does not block development.
- [ ] Update DEVELOPMENT_STATUS.md and DEVELOPMENT_LOG.md.

## Test organization
Append one focused test to object/object_test.go. Do not create another test file.

## Validation policy
Do not report tests passed unless executed. Separate local validation from GitHub Actions outcomes.


## Implementation record
- Added `TestDictionaryCopyFromCyclicMutationAndFailureAtomicity` to `object/object_test.go`.
- Covered two independent destinations copying the same cyclic source, replacement/deletion of a cyclic edge, repeated CopyFrom without duplicate keys, and insufficient-capacity failure preserving the destination snapshot.
- Test commits: `7a8a8ce14732384361c5e9a9ee84ea992599f60a`, fixture capacity correction `bf6125a77eb95bc2556e795c6ed8b552378d99be`, and safe field-wise snapshot comparison `114fad2b9bdb043316afa72c80577006c90ce5ab`.
- No production code changes and no new test files.
- Local gofmt and Go tests have not been executed; validation remains unverified.

- [x] Push CI 已检查：Go CI Run `50399557756` 与 Runner Diagnostic Run `50399557805` 均 completed/failure；Job `155498183333`、`155498183303` 的 `steps=null` 且 `logs_url=null`，无法确认失败原因。CI 失败不阻塞开发；本地测试未执行。
