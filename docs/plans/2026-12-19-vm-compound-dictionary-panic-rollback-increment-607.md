# Increment 607 — compound dictionary-stack mutation during callback panic

- Date: 2026-12-19
- Branch: main
- Status: Planned; implementation pending
- Module: vm
- Scope: combine dictionary-stack pointer replacement, mutation of the original dictionary stack, and a callback panic in one recovery regression.
- Rationale: Existing tests cover permanent dictionary metadata mutation and panic-time dictionary-scope rollback separately. The combined case verifies that deferred cleanup restores both the context's stack identity and the original stack contents when both are disturbed before a panic.
- Test placement: extend `vm/vm_test.go` near the existing dictionary rollback/panic tests; do not create a separate test file.
- Acceptance criteria:
  - [ ] Replace context.DictionaryStack and mutate the original stack before panicking.
  - [ ] Verify the original context stack pointer and exact original dictionary entries/order are restored.
  - [ ] Verify temporary/replacement references are not retained in the original stack backing storage.
  - [ ] Verify interpreter reuse after recovery.
  - [ ] Fix production code only if the combined regression reproduces a defect.
  - [ ] Run formatting and Go tests where possible; report unavailable validation honestly.
  - [ ] Record CI independently; CI failure does not block subsequent increments.
