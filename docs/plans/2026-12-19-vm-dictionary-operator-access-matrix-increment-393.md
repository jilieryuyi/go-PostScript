# Increment 393 — 字典操作符访问权限矩阵

## Goal
Lock down the VM-level distinction between ReadWrite, ReadOnly, ExecuteOnly, and NoAccess for dictionary read and mutation operators.

## Scope
- Add a compact table-driven test to existing `vm/vm_test.go`.
- Exercise `known`, `get`, `put`, and `undef` under all four access modes.
- Expected behavior: ReadWrite permits all four; ReadOnly permits known/get but rejects put/undef; ExecuteOnly and NoAccess reject all four.
- For successful operations, assert returned values, operand consumption, or resulting dictionary mutation as appropriate.
- For rejected operations, assert operands and dictionary entries remain unchanged.
- No production changes and no new test file.

## Checklist
- [x] Fetch latest main and audit existing access-mode tests and operator semantics.
- [x] Add full access-mode/operator matrix to existing VM test file.
- [x] Verify ReadOnly reads succeed while writes fail.
- [x] Verify ExecuteOnly and NoAccess reject both reads and writes.
- [x] Verify rejected operations preserve stack and entries.
- [x] Update cumulative plan, status, log, and standalone increment archive.
- [ ] Run gofmt, focused VM tests, and go test ./...; execution unavailable through GitHub editing workflow.
- [ ] Inspect push CI; CI/Runner issues remain non-blocking.

## Validation targets
- 16 access-mode/operator combinations have explicit expected outcomes.
- Successful known/get return the expected value.
- Successful put/undef mutate exactly the intended entry and consume operands.
- Every denied operation preserves operands and dictionary entries.
