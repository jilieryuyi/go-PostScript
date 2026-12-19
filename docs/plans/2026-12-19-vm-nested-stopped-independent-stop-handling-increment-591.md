# Increment 591 — independently catch stop in nested Stopped scopes

- Date: 2026-12-19
- Branch: `main`
- [x] Review existing nested Stopped tests; identify missing case where both inner and outer scopes independently catch a stop.
- [ ] Add regression to existing `vm/vm_test.go`: inner Stopped catches first stop, outer body resumes, then outer Stopped catches a second stop.
- [ ] Verify each scope returns its own true result, inner post-stop work is discarded, outer continuation runs, and outer post-stop work is discarded.
- [ ] Verify operand order and empty execution stack.
- [ ] Keep tests in `vm/vm_test.go`; change production code only if a defect is exposed.
- [ ] Record CI state; unavailable or failing CI does not block progress.
- [ ] Local formatting/tests only if actually run; do not claim unrun tests passed.
