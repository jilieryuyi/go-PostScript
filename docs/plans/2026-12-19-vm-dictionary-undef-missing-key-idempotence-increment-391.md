# Increment 391 — undef 缺失键幂等行为

## Goal
Specify and protect the PostScript dictionary `undef` behavior for an absent key: repeated deletion should succeed as a no-op, consume its operands, and leave unrelated entries untouched.

## Audit
- VM `operatorUndef` delegates to `Dictionary.Delete` and intentionally does not require the key to exist.
- Existing coverage tests deletion of present keys and error atomicity, but does not explicitly lock down repeated undef of an already-absent key.
- `known` and `get` provide complementary assertions that the key remains absent while unrelated entries remain readable.

## Scope
- Add one test to existing `vm/vm_test.go`; no new test file.
- Execute `undef` three times for the same missing key.
- After every call, assert no error, an empty operand stack, unchanged entry snapshot, and unchanged length/capacity.
- Verify `known` returns false for the missing key and `get` still returns the unrelated retained value.
- No production changes unless the test reveals a defect.

## Checklist
- [x] Inspect current main and operatorUndef/Dictionary.Delete semantics.
- [x] Add repeated missing-key undef idempotence test to existing vm/vm_test.go.
- [x] Verify successful no-op behavior, operand consumption, and unchanged dictionary snapshot.
- [x] Verify known(false) and unrelated get value after repeated undef.
- [x] Keep tests in existing module file; no production changes or new test files.
- [ ] Run gofmt, focused VM tests, and go test ./...; execution not available through current GitHub editing workflow.
- [x] Update cumulative plan, status, log, and standalone increment archive.
- [ ] Inspect push CI; CI/runner failures remain non-blocking.

## Validation targets
- Repeated undef of the same absent key returns nil.
- Each undef consumes exactly the dictionary/key operands.
- No unrelated entry is removed or modified.
- known returns false and unrelated get remains successful.
