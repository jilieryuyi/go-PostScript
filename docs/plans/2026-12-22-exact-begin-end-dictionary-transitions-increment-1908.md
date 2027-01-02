# Increment 1908 — Enforce exact begin/end dictionary-stack transitions

## Goal
Close a VM integrity-validation gap where a scope operator could reorder or replace dictionary-stack entries while preserving stack depth and still pass the begin/end transition check.

## Findings
- The prior begin validator accepted an unchanged stack depth without checking entry identity/order.
- The prior end validator had the same permissive unchanged-depth branch.
- A scope callback could therefore mutate caller-owned dictionary scopes at constant depth without triggering the expected integrity error.

## Implementation
- [x] Tightened begin validation to require exactly one appended entry and preserve every prior entry in order.
- [x] Tightened end validation to require exactly one removed top entry and preserve all remaining entries in order.
- [x] Added `TestExecuteRejectsSameDepthBeginAndEndDictionaryMutations` in the existing `vm/vm_test.go`.
- [x] Covered both operators, rollback of the original dictionary stack, and execution-resource cleanup.
- [ ] gofmt and focused VM regression test.
- [ ] Full Go tests, Race, configured Fuzz, Vet, and coverage gates.
- [ ] Hosted CI completion and remediation of any failures.

## Progress
- Implementation: 100%.
- Validation: pending; no local test execution is claimed.
- Production fix commit: `c83848ec1edfabf58efc776b2fe9798d602b9e00`.
- Regression test commit: `8010c8f47d888bd0ba0498c23adca47d4d33b3fd`.
