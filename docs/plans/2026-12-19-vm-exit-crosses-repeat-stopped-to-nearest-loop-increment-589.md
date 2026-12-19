# Increment 589 — exit crosses Repeat and Stopped to nearest Loop

- Date: 2026-12-19
- Branch: `main`
- [x] Review existing exit/stop tests and execution-marker removal semantics.
- [ ] Add one mixed nesting regression for outer Loop → Stopped → Repeat → inner Loop → exit.
- [ ] Verify exit removes only the nearest inner Loop scope, preserving the enclosing Repeat iteration and Stopped scope.
- [ ] Verify repeat continuation, normal Stopped completion, outer Loop continuation/exit, operand order, and empty execution stack.
- [ ] Keep the regression in `vm/vm_test.go`; change production code only if a real defect is exposed.
- [ ] Record CI status; CI failure or unavailable logs do not block progress.
- [ ] Run local formatting/tests only if available; never claim unrun tests passed.
