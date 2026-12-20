# Increment 1358 — OperandStack Clear storage-release regression

Date: 2026-12-20
Branch: `main`

## Starting evidence
- CI #50587802311 remains queued; test job #156094845817 has not started.
- `OperandStack.Clear` currently zeroes every live `object.Object` before truncating the slice, which prevents stale object references from remaining in the backing array.
- Existing `TestOperandStackBoundariesAndOrder` checks that Clear resets Len, but does not assert the backing slots are zeroed.
- VM tests are already consolidated in `vm/vm_test.go`.

## Plan

| Item | Work | Status |
|---|---|---|
| 1358.1 | Reconfirm CI and inspect Clear implementation/test coverage | [x] Complete |
| 1358.2 | Add a regression assertion that Clear zeroes all previously live backing-array slots | [ ] Pending |
| 1358.3 | Keep the assertion in existing `vm/vm_test.go` | [ ] Pending |
| 1358.4 | Run focused/full Go tests and inspect CI | [ ] Pending — runner queue remains blocked |
| 1358.5 | Update status with actual validation evidence | [ ] Pending |

## Guardrails
- Do not alter already-correct Clear behavior without evidence.
- Do not add a new test file.
- Do not claim test success until executed by a runner.
