# Increment 392 — 非法键失败后的字典操作恢复

## Goal
Ensure invalid dictionary keys rejected by `known`, `get`, and `undef` do not mutate the operand stack or dictionary, and do not prevent subsequent valid operations.

## Scope
- Add one focused test to existing `vm/vm_test.go`; no new test file.
- Use a null object as an invalid dictionary key.
- For each operator, assert an error, exact operand-stack preservation, unchanged entries, and unchanged length/capacity.
- Immediately after each failure, verify valid `known` and `get` still work.
- After all three failure cases, verify a valid `undef` succeeds and removes the entry.
- No production changes.

## Checklist
- [x] Fetch latest main and inspect dictionary key validation and operator failure paths.
- [x] Add sequential invalid-key failure/recovery test in existing VM test file.
- [x] Cover known/get/undef operand and dictionary atomicity.
- [x] Cover valid operations after each failure and valid undef after all failures.
- [x] Update cumulative plan, status, log, and increment archive.
- [ ] Run gofmt, focused VM tests, and go test ./...; execution unavailable through GitHub editing workflow.
- [ ] Inspect push CI; CI/Runner issues remain non-blocking.

## Validation targets
- Null keys are rejected by all three operators.
- Every rejected operation leaves operands and dictionary entries unchanged.
- Valid lookups succeed immediately after each rejected operation.
- A valid undef still succeeds after the sequence.
