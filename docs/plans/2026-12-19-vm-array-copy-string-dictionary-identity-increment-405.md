# Increment 405 — VM Array copy 字符串与字典引用身份

## Goal
Complete shallow-copy identity coverage for pointer-backed String and Dictionary values stored inside arrays.

## Audit findings
- Increment 403 already verifies nested Array and Procedure identity for managed arrays and inline Children arrays.
- Increment 404 verifies nested Array, String, and Procedure identity for dictionary values.
- Existing array-copy coverage did not explicitly verify nested String and Dictionary payload identity and shared mutation visibility.
- `operatorCopy` copies array elements as Object values; managed and inline array paths should preserve pointer-backed payloads without recursively cloning them.

## Scope
- Extend coverage in the existing `vm/vm_test.go`; do not create another test file.
- Exercise both managed `*object.Array` and legacy inline `Object.Children` array representations.
- Verify nested String and Dictionary payload pointers remain identical after copy.
- Mutate the nested String and Dictionary after copy and verify both source and destination arrays observe the changes.
- No production changes unless the regression test exposes a defect.

## Checklist
- [x] Inspect existing array-copy shallow identity coverage and avoid repeating nested Array/Procedure cases.
- [x] Inspect `operatorCopy` managed and inline array paths.
- [x] Add one focused test covering String/Dictionary identity and shared mutations for both array representations.
- [x] Keep the test in the existing VM module test file; no new test file.
- [x] Update cumulative plan, status, development log, and this increment archive.
- [ ] Run gofmt, focused VM tests, and `go test ./...`; execution status not yet verified.
- [x] Push CI 已检查：Go CI run 50387719368、Runner Diagnostic run 50387719028 均失败且对应 job `steps=null`，没有执行任何测试步骤；日志下载返回 404（无可用日志），归类为 CI/Runner 基础设施故障，不阻塞开发。

## Validation targets
- Managed and inline array copies preserve the exact nested String pointer.
- Managed and inline array copies preserve the exact nested Dictionary pointer.
- Mutations through the shared nested String and Dictionary remain visible through both source and destination arrays.
- Copy still returns the destination array object.
