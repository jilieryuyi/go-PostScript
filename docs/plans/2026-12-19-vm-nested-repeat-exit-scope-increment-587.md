# Increment 587 — nested repeat exit scope isolation

- Date: 2026-12-19
- Branch: `main`
- [x] Review existing nested Loop/Repeat/Stopped coverage to avoid duplicating already-tested combinations.
- [ ] Add a focused regression in existing `vm/vm_test.go` for nested Repeat inside Repeat.
- [ ] Verify `exit` terminates only the nearest Repeat, discards the remainder of that inner procedure, and leaves the outer Repeat continuation intact.
- [ ] Assert exact operand result, execution-stack cleanup, and interpreter reuse if applicable.
- [ ] Keep tests grouped in `vm/vm_test.go`; avoid production changes unless the regression exposes a defect.
- [ ] Run formatting/tests only if an executable Go environment is available; do not claim unrun tests passed.
- [ ] Record CI status and diagnostic availability; CI failure does not block development.
