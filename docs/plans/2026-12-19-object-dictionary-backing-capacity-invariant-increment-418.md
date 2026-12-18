# Increment 418 — Dictionary backing-capacity invariant test correction

## Goal
Make the Dictionary Delete storage-stability regression test distinguish the dictionary's logical entry limit from the Go slice's implementation backing capacity.

## Audit
- Dictionary.Capacity() is the fixed logical maximum accepted by Put/CopyFrom.
- The entries slice starts with zero capacity and grows according to Go's append growth policy; its actual cap is not required to equal Dictionary.Capacity().
- TestDictionaryDeleteNumericAliasesPreservesCapacityAndBackingStorage incorrectly asserted cap(dictionary.entries) == 5 after inserting five entries. Slice growth may allocate a larger backing capacity (for example 8), so the test encoded an implementation assumption unrelated to the public dictionary capacity.
- The actual Delete invariant under test is that deletion and reinsertion retain the same backing array and do not change the already-established slice capacity.

## Changes
- Update the existing assertion to capture cap(dictionary.entries) after filling the dictionary.
- Continue asserting Dictionary.Capacity() == 5 and assert the backing slice capacity remains equal to that captured value across deletes/reinserts.
- Keep the existing backing-array identity assertions.
- No production code changes and no new test files.

## Checklist
- [x] Audit logical capacity versus Go slice backing capacity.
- [x] Correct the existing test to assert stable backing capacity rather than equality with logical capacity.
- [x] Preserve backing-array identity checks across delete/reinsert operations.
- [x] Keep the change in object/object_test.go; no new test file.
- [x] Update cumulative plan, status, log, and this increment archive.
- [ ] Run gofmt, focused object tests, and go test ./...; execution unverified.
- [x] Push CI 已检查：Go CI Run 50392034043 与 Runner Diagnostic Run 50392034029 均 completed/failure；Go CI Job 155472275586、Runner Job 155472274641 均 steps=null，combined status 无 checks。未取得 Go 测试日志，无法判定测试是否执行或失败原因；gofmt/本地测试仍未验证。CI 故障不阻塞后续开发。

## Validation targets
- Logical dictionary capacity remains 5.
- Backing slice capacity is captured after filling and remains stable through Delete/Put operations.
- The backing array identity remains stable through Delete/Put operations.
