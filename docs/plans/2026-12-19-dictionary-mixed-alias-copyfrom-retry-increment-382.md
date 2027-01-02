# Increment 382 — Mixed alias CopyFrom capacity failure, retry, and reconciliation

## Goal
Verify that mixed string/name and integer/real aliases are normalized before capacity calculation, failed CopyFrom is atomic, and an identical retry succeeds after freeing one slot. Then delete/reinsert an alias and reconcile it through another CopyFrom without disturbing global insertion order.

## Checklist
- [x] Inspect existing repeated capacity-failure, alias normalization, delete/reinsert, and retry tests to identify the missing cross-family sequence.
- [x] Add one combined regression test to object/object_test.go; do not create another test file.
- [x] Build a full destination containing name, numeric, and marker keys.
- [x] Feed a legacy source snapshot with duplicate aliases from both key families and one new key.
- [x] Verify capacity failure leaves destination entries and a previously captured snapshot unchanged.
- [x] Delete one destination-only key and retry the exact same source successfully.
- [x] Verify duplicate aliases collapse before capacity accounting and last source values win.
- [x] Delete/reinsert the name alias through alternate representations, then CopyFrom again and verify updates retain the reinserted position.
- [x] Verify all aliases resolve to reconciled values and global order remains stable.
- [x] Keep production code unchanged and tests consolidated in object/object_test.go.
- [ ] Run gofmt, focused Dictionary tests, and go test ./...; execution remains unverified in this environment.
- [x] Inspect push CI: Go CI run 50381581091 and Runner Diagnostic run 50381581210 failed with empty job step lists; no test command executed, classify as runner infrastructure failure and continue.

## Scope
Test-only coverage for atomic capacity failure and recovery across mixed key-equivalence families, followed by delete/reinsert and reconciliation.
