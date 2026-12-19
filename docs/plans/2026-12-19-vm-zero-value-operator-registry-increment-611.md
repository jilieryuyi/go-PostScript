# Increment 611 — zero-value OperatorRegistry concurrency

- Date: 2026-12-19
- Branch: main
- Status: Planned; implementation pending
- Module: vm
- Scope: exercise the documented zero-value usability of OperatorRegistry under simultaneous first registrations and readers; verify post-panic reuse.
- Existing implementation review: Register initializes the operator map while holding the write lock; Has and Names safely read a nil map; Execute snapshots the callback under the read lock and invokes it after releasing the lock. No production change is planned unless regression coverage exposes a defect.
- Test placement: extend `vm/vm_test.go`; do not create a separate test file.
- Acceptance criteria:
  - [ ] A zero-value registry supports concurrent first registration attempts without panic or data race.
  - [ ] Concurrent readers can call Has and Names while the zero-value registry is initialized.
  - [ ] Duplicate first registration has exactly one winner; Names remains sorted and contains the name once.
  - [ ] The zero-value registry remains usable after a registered callback panics.
  - [ ] Run formatting and tests where possible; report validation accurately.
  - [ ] Record CI independently; CI failures do not block development.
