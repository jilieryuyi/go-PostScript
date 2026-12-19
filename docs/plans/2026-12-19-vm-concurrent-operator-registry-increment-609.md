# Increment 609 — concurrent OperatorRegistry registration and lookup

- Date: 2026-12-19
- Branch: main
- Status: Planned; implementation pending
- Module: vm
- Scope: exercise concurrent registration of the same operator name while readers enumerate, query, and execute registry entries.
- Rationale: the registry uses an RWMutex and promises concurrent-safe registration, lookup, enumeration, and execution. Existing coverage validates dynamic registration from an operator callback, but does not directly assert duplicate-registration arbitration under concurrent writers/readers.
- Test placement: extend registry-focused tests in `vm/vm_test.go`; do not create a separate test file.
- Acceptance criteria:
  - [ ] Launch multiple concurrent registrations for one name and assert exactly one succeeds.
  - [ ] Concurrent readers repeatedly call Has, Names, and Execute while registrations proceed.
  - [ ] Verify the winning operator is callable and registry enumeration remains deterministic and duplicate-free.
  - [ ] Verify invalid/duplicate registrations do not replace the winning implementation.
  - [ ] Run formatting and Go tests where possible; report unavailable validation honestly.
  - [ ] Record CI independently; CI failures do not block subsequent increments.
